package authn

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"net/http"
	"slices"
	"sync"
	"time"
)

const maxJWKSBytes = 64 << 10
const refreshInterval = 10 * time.Second

type keyCache struct {
	conf                 Config
	client               *http.Client
	mu                   sync.Mutex
	keys                 map[string]any
	expires, nextRefresh time.Time
	loading              chan struct{}
}

func (c *keyCache) key(ctx context.Context, kid string) (any, error) {
	c.mu.Lock()
	now := time.Now()
	if key := c.keys[kid]; key != nil && now.Before(c.expires) {
		c.mu.Unlock()
		return key, nil
	}
	flight := c.loading
	if flight == nil && !now.Before(c.nextRefresh) && ctx.Err() == nil {
		flight = make(chan struct{})
		c.loading = flight
		c.nextRefresh = now.Add(refreshInterval)
		go c.refresh(flight)
	}
	c.mu.Unlock()
	if flight != nil {
		select {
		case <-ctx.Done():
			return nil, ErrInvalidToken
		case <-flight:
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if key := c.keys[kid]; key != nil && time.Now().Before(c.expires) {
		return key, nil
	}
	return nil, ErrInvalidToken
}

func (c *keyCache) refresh(flight chan struct{}) {
	// A cancelled HTTP request must not cancel the lookup for other waiters.
	ctx, cancel := context.WithTimeout(context.Background(), c.conf.Timeout)
	defer cancel()
	keys, err := c.fetch(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil {
		c.keys = keys
		c.expires = time.Now().Add(c.conf.CacheTTL)
	}
	c.loading = nil
	close(flight)
}

type jwk struct {
	Kid, Kty, Alg, Use, Crv, X, Y, N, E string
	Ops                                 []string `json:"key_ops"`
}

func (c *keyCache) fetch(ctx context.Context) (map[string]any, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.conf.JWKS, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("signing keys unavailable")
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxJWKSBytes+1))
	if err != nil || len(data) > maxJWKSBytes {
		return nil, errors.New("invalid signing key document size")
	}
	var set struct{ Keys []jwk }
	if err := json.Unmarshal(data, &set); err != nil || len(set.Keys) > 64 || set.Keys == nil {
		return nil, errors.New("invalid signing key document")
	}
	keys := make(map[string]any, len(set.Keys))
	for _, raw := range set.Keys {
		if !validKeyID.MatchString(raw.Kid) || (raw.Alg != "" && raw.Alg != c.conf.Algorithm) ||
			(raw.Use != "" && raw.Use != "sig") || (raw.Ops != nil && !slices.Contains(raw.Ops, "verify")) {
			continue
		}
		if k := raw.publicKey(c.conf.Algorithm); k != nil {
			if keys[raw.Kid] != nil {
				return nil, errors.New("duplicate signing key identifier")
			}
			keys[raw.Kid] = k
		}
	}
	return keys, nil
}

func (j jwk) publicKey(algorithm string) any {
	decode := base64.RawURLEncoding.Strict().DecodeString
	switch {
	case algorithm == "ES256" && j.Kty == "EC" && j.Crv == "P-256":
		x, xerr := decode(j.X)
		y, yerr := decode(j.Y)
		if xerr == nil && yerr == nil && len(x) == 32 && len(y) == 32 {
			// Parse an uncompressed SEC1 point using the standard library.
			curve := elliptic.P256()
			px, py := elliptic.Unmarshal(curve, append(append([]byte{4}, x...), y...))
			if px != nil {
				return &ecdsa.PublicKey{Curve: curve, X: px, Y: py}
			}
		}
	case algorithm == "RS256" && j.Kty == "RSA":
		n, nerr := decode(j.N)
		e, eerr := decode(j.E)
		if nerr == nil && eerr == nil && len(n) >= 256 && len(n) <= 512 && len(e) > 0 && len(e) <= 4 {
			modulus := new(big.Int).SetBytes(n)
			exponent := new(big.Int).SetBytes(e).Int64()
			if modulus.BitLen() >= 2048 && modulus.Bit(0) == 1 && exponent >= 3 && exponent <= (1<<31)-1 && exponent%2 == 1 {
				return &rsa.PublicKey{N: modulus, E: int(exponent)}
			}
		}
	}
	return nil
}
