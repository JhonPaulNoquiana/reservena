package authn

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const subjectID = "00000000-0000-4000-8000-000000000011"

func ecKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func keySet(t *testing.T, kid string, key *ecdsa.PrivateKey) []byte {
	t.Helper()
	enc := base64.RawURLEncoding.EncodeToString
	b, err := json.Marshal(map[string]any{"keys": []jwk{{
		Kid: kid, Kty: "EC", Alg: "ES256", Use: "sig", Crv: "P-256",
		X: enc(key.X.FillBytes(make([]byte, 32))), Y: enc(key.Y.FillBytes(make([]byte, 32))),
	}}})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func token(t *testing.T, issuer, kid string, key any, method jwt.SigningMethod, edit func(jwt.MapClaims)) string {
	t.Helper()
	now := time.Now()
	c := jwt.MapClaims{
		"iss": issuer, "aud": "authenticated", "exp": now.Add(time.Minute).Unix(),
		"iat": now.Add(-time.Minute).Unix(), "sub": subjectID,
		"session_id": "00000000-0000-4000-8000-000000000013", "role": "authenticated",
	}
	if edit != nil {
		edit(c)
	}
	j := jwt.NewWithClaims(method, c)
	if kid != "" {
		j.Header["kid"] = kid
	}
	s, err := j.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func localVerifier(t *testing.T, handler http.Handler) *Verifier {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	c, err := Load(func(k string) string { return map[string]string{"AUTH_ENABLED": "true", "SUPABASE_URL": server.URL}[k] }, "test")
	if err != nil {
		t.Fatal(err)
	}
	return NewVerifier(c)
}

func TestVerifiedClaims(t *testing.T) {
	key, other := ecKey(t), ecKey(t)
	doc := keySet(t, "key-a", key)
	v := localVerifier(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/v1/.well-known/jwks.json" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(doc)
	}))
	id, err := v.Verify(context.Background(), token(t, v.conf.Issuer, "key-a", key, jwt.SigningMethodES256, nil))
	if err != nil || id.Subject.String() != subjectID {
		t.Fatal("valid identity rejected")
	}
	for _, tc := range []struct {
		name string
		edit func(jwt.MapClaims)
	}{
		{"issuer", func(c jwt.MapClaims) { c["iss"] = "https://other.example.invalid/auth/v1" }},
		{"audience", func(c jwt.MapClaims) { c["aud"] = "anon" }},
		{"absent_audience", func(c jwt.MapClaims) { delete(c, "aud") }},
		{"expired", func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Second).Unix() }},
		{"absent_expiry", func(c jwt.MapClaims) { delete(c, "exp") }},
		{"future_nbf", func(c jwt.MapClaims) { c["nbf"] = time.Now().Add(time.Minute).Unix() }},
		{"future_issued_at", func(c jwt.MapClaims) { c["iat"] = time.Now().Add(time.Minute).Unix() }},
		{"invalid_subject", func(c jwt.MapClaims) { c["sub"] = "invalid" }},
		{"missing_session", func(c jwt.MapClaims) { delete(c, "session_id") }},
		{"service_role", func(c jwt.MapClaims) { c["role"] = "service_role" }},
		{"anonymous", func(c jwt.MapClaims) { c["is_anonymous"] = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if id, err := v.Verify(context.Background(), token(t, v.conf.Issuer, "key-a", key, jwt.SigningMethodES256, tc.edit)); err == nil || id.Subject.Valid {
				t.Fatal("invalid claims produced an identity")
			}
		})
	}
	for _, tc := range []struct{ name, value string }{
		{"malformed", "not-a-jwt"},
		{"wrong_key", token(t, v.conf.Issuer, "key-a", other, jwt.SigningMethodES256, nil)},
		{"missing_kid", token(t, v.conf.Issuer, "", key, jwt.SigningMethodES256, nil)},
		{"unknown_kid", token(t, v.conf.Issuer, "unknown", key, jwt.SigningMethodES256, nil)},
		{"unsigned", token(t, v.conf.Issuer, "key-a", jwt.UnsafeAllowNoneSignatureType, jwt.SigningMethodNone, nil)},
		{"symmetric", token(t, v.conf.Issuer, "key-a", []byte("synthetic-testing-only"), jwt.SigningMethodHS256, nil)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := v.Verify(context.Background(), tc.value); err == nil {
				t.Fatal("invalid token accepted")
			}
		})
	}
}

func TestJWKSConcurrencyRotationAndExpiry(t *testing.T) {
	old, next := ecKey(t), ecKey(t)
	var hits atomic.Int32
	var doc atomic.Value
	doc.Store(keySet(t, "previous", old))
	var outage atomic.Bool
	v := localVerifier(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		if outage.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write(doc.Load().([]byte))
	}))
	previous := token(t, v.conf.Issuer, "previous", old, jwt.SigningMethodES256, nil)
	current := token(t, v.conf.Issuer, "current", next, jwt.SigningMethodES256, nil)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() {
			if _, err := v.Verify(context.Background(), previous); err != nil {
				t.Error("concurrent verification failed")
			}
		})
	}
	wg.Wait()
	if hits.Load() != 1 {
		t.Fatal("cold request was not coalesced")
	}
	if _, err := v.Verify(context.Background(), current); err == nil || hits.Load() != 1 {
		t.Fatal("unknown key bypassed refresh limit")
	}
	doc.Store(keySet(t, "current", next))
	v.keys.nextRefresh = time.Time{}
	if _, err := v.Verify(context.Background(), current); err != nil || hits.Load() != 2 {
		t.Fatal("rotated key not verified after refresh")
	}
	if _, err := v.Verify(context.Background(), previous); err == nil {
		t.Fatal("removed key still trusted")
	}
	outage.Store(true)
	v.keys.expires, v.keys.nextRefresh = time.Time{}, time.Time{}
	if _, err := v.Verify(context.Background(), current); err == nil || hits.Load() != 3 {
		t.Fatal("expired key cache allowed authentication during outage")
	}
}

func TestJWKSTimeout(t *testing.T) {
	key := ecKey(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() }))
	defer server.Close()
	v := NewVerifier(Config{Issuer: server.URL, JWKS: server.URL, Algorithm: "ES256", Timeout: 50 * time.Millisecond, CacheTTL: time.Minute})
	if _, err := v.Verify(context.Background(), token(t, v.conf.Issuer, "timeout", key, jwt.SigningMethodES256, nil)); err == nil {
		t.Fatal("timeout yielded a verified identity")
	}
}

func TestConfiguredRSA(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := json.Marshal(map[string]any{"keys": []jwk{{
		Kid: "rsa-key", Kty: "RSA", Alg: "RS256",
		N: base64.RawURLEncoding.EncodeToString(key.N.Bytes()), E: "AQAB",
	}}})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(doc) }))
	defer server.Close()
	v := NewVerifier(Config{Issuer: server.URL, JWKS: server.URL, Algorithm: "RS256", Timeout: time.Second, CacheTTL: time.Minute})
	if _, err := v.Verify(context.Background(), token(t, v.conf.Issuer, "rsa-key", key, jwt.SigningMethodRS256, nil)); err != nil {
		t.Fatal("configured RSA signing key failed")
	}
}

func TestAuthConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name, env, origin, enabled string
		want                       bool
	}{
		{"disabled_dev", "development", "", "", true},
		{"required_production", "production", "", "", false},
		{"official_origin", "production", "https://example.supabase.co", "true", true},
		{"allow_test_loopback", "test", "http://127.0.0.1:54321", "true", true},
		{"deny_production_loopback", "production", "https://127.0.0.1", "true", false},
		{"deny_external", "development", "https://example.invalid", "true", false},
		{"deny_origin_credentials", "production", "https://user@example.supabase.co", "true", false},
		{"deny_path", "production", "https://example.supabase.co/other", "true", false},
		{"deny_query", "production", "https://example.supabase.co?other=true", "true", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := Load(func(k string) string {
				return map[string]string{"SUPABASE_URL": tc.origin, "AUTH_ENABLED": tc.enabled}[k]
			}, tc.env)
			if (err == nil) != tc.want {
				t.Fatal("unexpected configuration result")
			}
			if tc.want && c.Enabled && c.JWKS != tc.origin+"/auth/v1/.well-known/jwks.json" {
				t.Fatal("JWKS must be derived from the approved origin")
			}
		})
	}
}
