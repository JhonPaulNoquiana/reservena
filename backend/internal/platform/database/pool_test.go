package database

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestSafeFailureClassification(t *testing.T) {
	for _, tc := range []struct {
		name   string
		source error
		kind   string
	}{
		{"cancelled", context.Canceled, "cancelled"}, {"timeout", context.DeadlineExceeded, "timeout"},
		{"dns", &net.DNSError{Err: "sensitive-value", Name: "private.invalid"}, "dns_resolution_failed"},
		{"authentication", &pgconn.PgError{Code: "28P01", Message: "sensitive-value"}, "authentication_failed"},
		{"certificate", x509.UnknownAuthorityError{}, "certificate_verification_failed"},
		{"query", errors.New("sensitive-value"), "query_failed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Sanitize(fmt.Errorf("connection details: %w", tc.source), "query_failed")
			if err.Error() != "database: "+tc.kind || strings.Contains(fmt.Sprintf("%+v", err), "sensitive-value") || errors.Unwrap(err) != nil {
				t.Fatal("unsafe failure classification")
			}
		})
	}
	if Sanitize(nil, "query_failed") != nil {
		t.Fatal("successful operation became an error")
	}
}

func TestRejectsEffectiveTLSFallback(t *testing.T) {
	for _, mutation := range []string{"plaintext", "fallback", "hostname", "minimum_version"} {
		t.Run(mutation, func(t *testing.T) {
			c, err := load(settings(t), "test")
			if err != nil {
				t.Fatal(err)
			}
			switch mutation {
			case "plaintext":
				c.pool.ConnConfig.TLSConfig = nil
			case "fallback":
				c.pool.ConnConfig.Fallbacks = []*pgconn.FallbackConfig{{Host: "alternate.invalid", Port: 5432}}
			case "hostname":
				c.pool.ConnConfig.TLSConfig.ServerName = "alternate.invalid"
			case "minimum_version":
				c.pool.ConnConfig.TLSConfig.MinVersion = 0
			}
			if _, err := Open(context.Background(), c); err == nil || err.Error() != "database: invalid_tls_policy" {
				t.Fatal("weakened effective TLS policy accepted")
			}
		})
	}
}
