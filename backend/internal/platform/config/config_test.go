package config

import (
	"strings"
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	c, err := Load(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	if c.Address() != "127.0.0.1:8080" || c.AppName != "reservena-api" || c.Environment != "development" || c.ReadTimeout != 10*time.Second || c.AllowedOrigins[0] != "http://localhost:5173" {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestInvalidConfiguration(t *testing.T) {
	for _, tc := range []struct{ name, key, value string }{
		{"environment", "APP_ENV", "prod"}, {"name", "APP_NAME", "invalid name"}, {"host", "HTTP_HOST", "invalid host"},
		{"port_zero", "HTTP_PORT", "0"}, {"port_large", "HTTP_PORT", "65536"}, {"port_text", "HTTP_PORT", "eighty"},
		{"duration_text", "HTTP_READ_TIMEOUT", "bad"}, {"duration_zero", "HTTP_IDLE_TIMEOUT", "0s"}, {"duration_negative", "HTTP_SHUTDOWN_TIMEOUT", "-1s"}, {"duration_huge", "HTTP_WRITE_TIMEOUT", "10m"},
		{"header_timeout", "HTTP_READ_HEADER_TIMEOUT", "20s"}, {"log", "LOG_LEVEL", "verbose"}, {"log_offset", "LOG_LEVEL", "INFO+1"},
		{"wildcard", "CORS_ALLOWED_ORIGINS", "*"}, {"path", "CORS_ALLOWED_ORIGINS", "https://example.invalid/path"}, {"credentials", "CORS_ALLOWED_ORIGINS", "https://user:placeholder@example.invalid"},
		{"query", "CORS_ALLOWED_ORIGINS", "https://example.invalid?q=x"}, {"fragment", "CORS_ALLOWED_ORIGINS", "https://example.invalid#x"}, {"empty_origin", "CORS_ALLOWED_ORIGINS", "https://example.invalid,"}, {"bad_origin_port", "CORS_ALLOWED_ORIGINS", "http://localhost:99999"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(func(key string) string {
				if key == tc.key {
					return tc.value
				}
				return ""
			})
			if err == nil {
				t.Fatal("expected startup validation error")
			}
		})
	}
}

func TestProductionRequiresExplicitHTTPSOrigins(t *testing.T) {
	for _, origin := range []string{"", "http://example.invalid"} {
		_, err := Load(func(k string) string {
			if k == "APP_ENV" {
				return "production"
			}
			if k == "CORS_ALLOWED_ORIGINS" {
				return origin
			}
			return ""
		})
		if err == nil {
			t.Fatal("unsafe production configuration accepted")
		}
	}
	c, err := Load(func(k string) string {
		if k == "APP_ENV" {
			return "production"
		}
		if k == "CORS_ALLOWED_ORIGINS" {
			return "https://example.invalid,https://other.example.invalid"
		}
		return ""
	})
	if len(c.AllowedOrigins) != 2 || err == nil || !strings.Contains(err.Error(), "database connectivity is required") {
		t.Fatalf("valid origins must advance to the new required-database gate: %v", err)
	}
}
