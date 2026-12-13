package database

import (
	"context"
	"crypto/rand"
	"crypto/tls"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/testsupport"
)

func settings(t *testing.T) map[string]string {
	t.Helper()
	dir := t.TempDir()
	if err := testsupport.Certificates(dir, "db.example.invalid"); err != nil {
		t.Fatal("fixture generation failed")
	}
	u := url.URL{Scheme: "postgresql", Host: "db.example.invalid:5432", Path: "/postgres", User: url.UserPassword("example", rand.Text()+"@#?%&"), RawQuery: "sslmode=verify-full"}
	return map[string]string{"DATABASE_ENABLED": "true", "DATABASE_CONNECTION_MODE": "direct", "DATABASE_URL": u.String(), "DATABASE_ALLOWED_HOST": "db.example.invalid", "DATABASE_SSL_ROOT_CERT": filepath.Join(dir, "ca.crt")}
}

func load(values map[string]string, environment string) (Config, error) {
	return Load(func(k string) string { return values[k] }, environment)
}

func TestDefaultsAndDisabled(t *testing.T) {
	c, err := load(nil, "development")
	if err != nil {
		t.Fatal(err)
	}
	if c.Enabled || c.pool != nil || c.MaxConns != 5 || c.MinConns != 0 || c.PingTimeout != 3*time.Second || c.ConnectTimeout != 5*time.Second || c.MaxConnLifetime != 30*time.Minute || c.MaxConnIdleTime != 5*time.Minute || c.HealthCheckPeriod != time.Minute || c.Mode != "session" {
		t.Fatal("incorrect conservative defaults")
	}
	if _, err := Open(context.Background(), c); err == nil {
		t.Fatal("disabled database opened")
	}
}

func TestConfigValidation(t *testing.T) {
	for _, tc := range []struct{ name, key, value string }{
		{"boolean", "DATABASE_ENABLED", "1"}, {"zero_max", "DATABASE_MAX_CONNS", "0"}, {"negative_max", "DATABASE_MAX_CONNS", "-1"}, {"large_max", "DATABASE_MAX_CONNS", "101"}, {"bad_max", "DATABASE_MAX_CONNS", "many"}, {"negative_min", "DATABASE_MIN_CONNS", "-1"}, {"min_above_max", "DATABASE_MIN_CONNS", "6"},
		{"bad_duration", "DATABASE_CONNECT_TIMEOUT", "invalid"}, {"negative_duration", "DATABASE_PING_TIMEOUT", "-1s"}, {"zero_lifetime", "DATABASE_MAX_CONN_LIFETIME", "0s"}, {"too_long_idle", "DATABASE_MAX_CONN_IDLE_TIME", "48h"}, {"zero_health", "DATABASE_HEALTH_CHECK_PERIOD", "0s"}, {"mode", "DATABASE_CONNECTION_MODE", "transaction"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := load(map[string]string{tc.key: tc.value}, "development"); err == nil {
				t.Fatal("invalid configuration accepted")
			}
		})
	}
}

func TestRequiredSettingsAndURLPolicy(t *testing.T) {
	base := settings(t)
	for _, key := range []string{"DATABASE_URL", "DATABASE_ALLOWED_HOST", "DATABASE_SSL_ROOT_CERT"} {
		t.Run("missing_"+key, func(t *testing.T) {
			m := copySettings(base)
			delete(m, key)
			if _, err := load(m, "test"); err == nil {
				t.Fatal("missing setting accepted")
			}
		})
	}
	for _, mode := range []string{"disable", "require", "prefer", "allow", "verify-ca", ""} {
		t.Run("ssl_"+mode, func(t *testing.T) {
			m := copySettings(base)
			u, _ := url.Parse(m["DATABASE_URL"])
			u.RawQuery = "sslmode=" + mode
			m["DATABASE_URL"] = u.String()
			if _, err := load(m, "test"); err == nil {
				t.Fatal("insecure TLS accepted")
			}
		})
	}
	for _, query := range []string{"sslmode=verify-full&host=alternate.invalid", "sslmode=verify-full&sslmode=disable", "sslmode=verify-full&service=unexpected", "sslmode=verify-full&sslrootcert=other", "sslmode=verify-full&options=unsafe", "sslmode=verify-full&hostaddr=127.0.0.1"} {
		t.Run("override_"+strings.Split(query, "&")[1], func(t *testing.T) {
			m := copySettings(base)
			u, _ := url.Parse(m["DATABASE_URL"])
			u.RawQuery = query
			m["DATABASE_URL"] = u.String()
			if _, err := load(m, "test"); err == nil {
				t.Fatal("URL override accepted")
			}
		})
	}
	for _, raw := range []string{"not a URL", "postgresql://", "postgresql://user@db.example.invalid:5432/postgres?sslmode=verify-full", "postgresql://user:placeholder@db.example.invalid:6543/postgres?sslmode=verify-full", "postgresql://user:placeholder@first.invalid,other.invalid:5432/postgres?sslmode=verify-full"} {
		if _, err := func() (Config, error) { m := copySettings(base); m["DATABASE_URL"] = raw; return load(m, "test") }(); err == nil {
			t.Fatal("invalid URL accepted")
		}
	}
	m := copySettings(base)
	m["DATABASE_ALLOWED_HOST"] = "alternate.invalid"
	if _, err := load(m, "test"); err == nil {
		t.Fatal("unapproved host accepted")
	}
	m = copySettings(base)
	m["DATABASE_ENABLED"] = "false"
	if _, err := load(m, "test"); err == nil {
		t.Fatal("supplied settings silently disabled")
	}
}

func TestCertificateFiles(t *testing.T) {
	base := settings(t)
	for _, contents := range []string{"", "not PEM", "-----BEGIN CERTIFICATE-----\ninvalid\n-----END CERTIFICATE-----"} {
		m := copySettings(base)
		path := filepath.Join(t.TempDir(), "bad.crt")
		if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
		m["DATABASE_SSL_ROOT_CERT"] = path
		if _, err := load(m, "test"); err == nil {
			t.Fatal("bad CA accepted")
		}
	}
	m := copySettings(base)
	m["DATABASE_SSL_ROOT_CERT"] = filepath.Join(t.TempDir(), "missing.crt")
	if _, err := load(m, "test"); err == nil {
		t.Fatal("missing CA accepted")
	}
	m = copySettings(base)
	m["DATABASE_SSL_ROOT_CERT"] = t.TempDir()
	if _, err := load(m, "test"); err == nil {
		t.Fatal("directory accepted as CA")
	}
}

func TestTLSSettingsRedactionAndProduction(t *testing.T) {
	values := settings(t)
	c, err := load(values, "production")
	if err != nil {
		t.Fatal(err)
	}
	if c.pool.ConnConfig.TLSConfig.InsecureSkipVerify || c.pool.ConnConfig.TLSConfig.ServerName != "db.example.invalid" || c.pool.ConnConfig.TLSConfig.MinVersion < tls.VersionTLS12 || len(c.pool.ConnConfig.Fallbacks) != 0 {
		t.Fatal("TLS verification/fallback policy incorrect")
	}
	u, _ := url.Parse(values["DATABASE_URL"])
	password, _ := u.User.Password()
	if c.pool.ConnConfig.Password != password {
		t.Fatal("special-character password was not decoded correctly")
	}
	for _, text := range []string{fmt.Sprintf("%v", c), fmt.Sprintf("%+v", c), fmt.Sprintf("%#v", c), c.LogValue().String()} {
		if strings.Contains(text, password) || strings.Contains(text, "db.example.invalid") {
			t.Fatal("configuration leaked secrets")
		}
	}
	for _, environment := range []string{"production", "staging"} {
		if _, err := load(nil, environment); err == nil {
			t.Fatal("production database was optional")
		}
	}
	for _, key := range strings.Fields("PGHOST PGSERVICE PGPASSWORD PGSSLCERTMODE PGSSLROOTCERT PGOPTIONS PGSSLMODE PGTARGETSESSIONATTRS") {
		m := copySettings(values)
		m[key] = "unexpected"
		if _, err := load(m, "test"); err == nil {
			t.Fatal("ambient override accepted")
		}
	}
	// Revalidate the effective policy immediately before any network attempt.
	c.pool.ConnConfig.TLSConfig.InsecureSkipVerify = true
	if _, err := Open(context.Background(), c); err == nil {
		t.Fatal("effective TLS bypass accepted")
	}
}

func copySettings(m map[string]string) map[string]string {
	n := make(map[string]string, len(m))
	for k, v := range m {
		n[k] = v
	}
	return n
}
