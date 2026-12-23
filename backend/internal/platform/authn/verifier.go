package authn

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var (
	validKeyID      = regexp.MustCompile("^[a-zA-Z0-9_-]{1,128}$")
	validUUID       = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$")
	ErrInvalidToken = errors.New("invalid authentication token")
)

type Identity struct{ Subject pgtype.UUID }

type claims struct {
	jwt.RegisteredClaims
	Role      string
	SessionID string `json:"session_id"`
	Anonymous bool   `json:"is_anonymous"`
}

type Verifier struct {
	conf   Config
	parser *jwt.Parser
	keys   keyCache
}

func NewVerifier(c Config) *Verifier {
	return &Verifier{
		conf: c,
		parser: jwt.NewParser(jwt.WithValidMethods([]string{c.Algorithm}), jwt.WithIssuer(c.Issuer),
			jwt.WithAudience("authenticated"), jwt.WithExpirationRequired(), jwt.WithIssuedAt(),
			jwt.WithLeeway(5*time.Second), jwt.WithStrictDecoding()),
		keys: keyCache{conf: c, client: &http.Client{
			Timeout:       c.Timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		}},
	}
}

func ParseID(raw string) (pgtype.UUID, bool) {
	var id pgtype.UUID
	if !validUUID.MatchString(raw) || id.Scan(raw) != nil || id.Bytes == [16]byte{} {
		return pgtype.UUID{}, false
	}
	return id, true
}

func (v *Verifier) Verify(ctx context.Context, raw string) (Identity, error) {
	if len(raw) > 8192 || strings.Count(raw, ".") != 2 {
		return Identity{}, ErrInvalidToken
	}
	var identity Identity
	var c claims
	_, err := v.parser.ParseWithClaims(raw, &c, func(t *jwt.Token) (any, error) {
		kid, ok := t.Header["kid"].(string)
		if !ok || !validKeyID.MatchString(kid) || t.Header["typ"] != "JWT" ||
			t.Header["crit"] != nil || c.Issuer != v.conf.Issuer || c.Role != "authenticated" ||
			c.Anonymous || c.IssuedAt == nil || c.ExpiresAt == nil || !c.IssuedAt.Before(c.ExpiresAt.Time) ||
			!c.ExpiresAt.After(time.Now()) {
			return nil, ErrInvalidToken
		}
		id, ok := ParseID(c.Subject)
		if !ok {
			return nil, ErrInvalidToken
		}
		if _, ok := ParseID(c.SessionID); !ok {
			return nil, ErrInvalidToken
		}
		identity.Subject = id
		return v.keys.key(ctx, kid)
	})
	if err != nil {
		return Identity{}, ErrInvalidToken
	}
	return identity, nil
}
