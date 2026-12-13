// Package database owns connectivity only. It creates no schema or business data.
package database

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Config keeps connection secrets private and redacts all formatting/logging.
type Config struct {
	Enabled                                                                          bool
	Mode                                                                             string
	MaxConns, MinConns                                                               int32
	ConnectTimeout, PingTimeout, MaxConnLifetime, MaxConnIdleTime, HealthCheckPeriod time.Duration
	pool                                                                             *pgxpool.Config
}

func (c Config) String() string       { return "database configuration (redacted)" }
func (c Config) GoString() string     { return c.String() }
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

// Load consumes only DATABASE_* settings. Ambient libpq settings are rejected
// whenever enabled, before pgx can read service/password/TLS files or overrides.
func Load(lookup func(string) string, environment string) (Config, error) {
	c := Config{Mode: "session", MaxConns: 5, ConnectTimeout: 5 * time.Second, PingTimeout: 3 * time.Second, MaxConnLifetime: 30 * time.Minute, MaxConnIdleTime: 5 * time.Minute, HealthCheckPeriod: time.Minute}
	if raw := lookup("DATABASE_ENABLED"); raw != "" {
		if raw != "true" && raw != "false" {
			return c, invalid("DATABASE_ENABLED must be true or false")
		}
		c.Enabled = raw == "true"
	}
	if raw := lookup("DATABASE_CONNECTION_MODE"); raw != "" {
		c.Mode = raw
	}
	if c.Mode != "session" && c.Mode != "direct" {
		return c, invalid("DATABASE_CONNECTION_MODE must be session or direct")
	}
	for _, s := range []struct {
		name string
		dst  *int32
		min  int64
	}{{"DATABASE_MAX_CONNS", &c.MaxConns, 1}, {"DATABASE_MIN_CONNS", &c.MinConns, 0}} {
		if raw := lookup(s.name); raw != "" {
			n, e := strconv.ParseInt(raw, 10, 32)
			if e != nil || n < s.min || n > 100 {
				return c, invalid(s.name + " is outside its allowed range (maximum 100)")
			}
			*s.dst = int32(n)
		}
	}
	if c.MinConns > c.MaxConns {
		return c, invalid("DATABASE_MIN_CONNS cannot exceed DATABASE_MAX_CONNS")
	}
	for _, s := range []struct {
		name string
		dst  *time.Duration
		max  time.Duration
	}{
		{"DATABASE_CONNECT_TIMEOUT", &c.ConnectTimeout, time.Minute}, {"DATABASE_PING_TIMEOUT", &c.PingTimeout, 30 * time.Second},
		{"DATABASE_MAX_CONN_LIFETIME", &c.MaxConnLifetime, 24 * time.Hour}, {"DATABASE_MAX_CONN_IDLE_TIME", &c.MaxConnIdleTime, 24 * time.Hour}, {"DATABASE_HEALTH_CHECK_PERIOD", &c.HealthCheckPeriod, time.Hour},
	} {
		if raw := lookup(s.name); raw != "" {
			d, e := time.ParseDuration(raw)
			if e != nil || d <= 0 || d > s.max {
				return c, invalid(s.name + " must be a positive bounded duration")
			}
			*s.dst = d
		}
	}
	if !c.Enabled {
		if environment == "production" || environment == "staging" {
			return c, invalid("database connectivity is required outside development/test")
		}
		if lookup("DATABASE_URL") != "" || lookup("DATABASE_SSL_ROOT_CERT") != "" || lookup("DATABASE_ALLOWED_HOST") != "" {
			return c, invalid("database settings supplied while DATABASE_ENABLED=false")
		}
		return c, nil
	}
	if err := rejectAmbient(lookup); err != nil {
		return c, err
	}
	u, err := url.Parse(lookup("DATABASE_URL"))
	if err != nil || u == nil || (u.Scheme != "postgresql" && u.Scheme != "postgres") || u.Hostname() == "" || u.User == nil || u.User.Username() == "" || u.Fragment != "" || strings.Contains(u.Host, ",") || u.Port() != "5432" || !regexp.MustCompile(`^/[A-Za-z0-9_-]+$`).MatchString(u.Path) {
		return c, invalid("DATABASE_URL must be a single-host PostgreSQL URL with explicit port 5432 and database")
	}
	password, ok := u.User.Password()
	if !ok || password == "" {
		return c, invalid("DATABASE_URL requires an explicitly encoded password")
	}
	approved := lookup("DATABASE_ALLOWED_HOST")
	if approved == "" || approved != u.Hostname() || (!regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]*$`).MatchString(approved) && net.ParseIP(approved) == nil) {
		return c, invalid("DATABASE_ALLOWED_HOST must match the single approved connection host")
	}
	poolerHost := strings.HasSuffix(strings.ToLower(approved), ".pooler.supabase.com")
	if (c.Mode == "session" && !poolerHost) || (c.Mode == "direct" && poolerHost) {
		return c, invalid("connection mode does not match the approved endpoint; use the exact Dashboard Session Pooler or explicitly select direct")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(query) != 1 || len(query["sslmode"]) != 1 || query.Get("sslmode") != "verify-full" {
		return c, invalid("DATABASE_URL permits only sslmode=verify-full; other URL options and TLS fallbacks are forbidden")
	}
	certPath := lookup("DATABASE_SSL_ROOT_CERT")
	if certPath == "" {
		return c, invalid("DATABASE_SSL_ROOT_CERT is required")
	}
	root, err := loadRoot(certPath)
	if err != nil {
		return c, err
	}
	query.Set("sslrootcert", certPath)
	u.RawQuery = query.Encode()
	pc, err := pgxpool.ParseConfig(u.String())
	if err != nil {
		return c, invalid("database connection configuration could not be parsed")
	}
	// Set the complete interdependent host/TLS/fallback group explicitly. There is
	// no plaintext or alternate-host fallback, even after certificate failure.
	pc.ConnConfig.Host = approved
	pc.ConnConfig.Port = 5432
	pc.ConnConfig.Fallbacks = nil
	pc.ConnConfig.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: root, ServerName: approved, Certificates: []tls.Certificate{}}
	pc.ConnConfig.SSLNegotiation = "postgres"
	pc.ConnConfig.SSLCertMode = "disable"
	pc.ConnConfig.ValidateConnect = nil
	pc.ConnConfig.ConnectTimeout = c.ConnectTimeout
	pc.ConnConfig.RuntimeParams = map[string]string{"application_name": "reservena-api", "timezone": "UTC", "default_transaction_read_only": "on"}
	pc.ConnConfig.DialFunc = (&net.Dialer{Timeout: c.ConnectTimeout, KeepAlive: 30 * time.Second}).DialContext
	pc.ConnConfig.LookupFunc = net.DefaultResolver.LookupHost
	pc.MaxConns = c.MaxConns
	pc.MinConns = c.MinConns
	pc.MaxConnLifetime = c.MaxConnLifetime
	pc.MaxConnIdleTime = c.MaxConnIdleTime
	pc.HealthCheckPeriod = c.HealthCheckPeriod
	c.pool = pc
	return c, nil
}

func rejectAmbient(lookup func(string) string) error {
	for _, key := range strings.Fields("PGHOST PGHOSTADDR PGPORT PGDATABASE PGUSER PGPASSWORD PGPASSFILE PGSERVICE PGSERVICEFILE PGSSLMODE PGSSLCERT PGSSLCERTMODE PGSSLKEY PGSSLROOTCERT PGSSLPASSWORD PGOPTIONS PGAPPNAME PGCONNECT_TIMEOUT PGTARGETSESSIONATTRS PGTZ PGMINPROTOCOLVERSION PGMAXPROTOCOLVERSION PGSSLSNI PGSSLNEGOTIATION PGCHANNELBINDING PGREQUIREAUTH") {
		if lookup(key) != "" {
			return invalid("ambient libpq configuration is forbidden; use validated DATABASE settings only")
		}
	}
	return nil
}

func loadRoot(path string) (*x509.CertPool, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, invalid("database CA certificate is missing or unreadable")
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil, invalid("database CA must be a regular PEM file no larger than 1 MiB")
	}
	data, err := io.ReadAll(io.LimitReader(file, (1<<20)+1))
	if err != nil || len(data) > 1<<20 {
		return nil, invalid("database CA certificate is unreadable")
	}
	root := x509.NewCertPool()
	count := 0
	for len(strings.TrimSpace(string(data))) > 0 {
		data = []byte(strings.TrimSpace(string(data)))
		if !strings.HasPrefix(string(data), "-----BEGIN CERTIFICATE-----") {
			return nil, invalid("database CA must contain only PEM certificates")
		}
		block, rest := pem.Decode(data)
		if block == nil || block.Type != "CERTIFICATE" {
			return nil, invalid("database CA must contain only PEM certificates")
		}
		cert, e := x509.ParseCertificate(block.Bytes)
		if e != nil || !cert.IsCA {
			return nil, invalid("database CA certificate is malformed or is not a CA")
		}
		root.AddCert(cert)
		count++
		data = rest
	}
	if count == 0 {
		return nil, invalid("database CA certificate is empty")
	}
	return root, nil
}

func invalid(detail string) error { return fmt.Errorf("database configuration: %s", detail) }
