package database

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Failure deliberately retains no raw driver error or connection identifiers.
type Failure struct{ Kind string }

func (e *Failure) Error() string { return "database: " + e.Kind }

func Sanitize(err error, fallback string) error {
	if err == nil {
		return nil
	}
	kind := fallback
	var dns *net.DNSError
	var pg *pgconn.PgError
	var cert *tls.CertificateVerificationError
	var authority x509.UnknownAuthorityError
	var hostname x509.HostnameError
	var invalidCert x509.CertificateInvalidError
	var network net.Error
	switch {
	case errors.Is(err, context.Canceled):
		kind = "cancelled"
	case errors.Is(err, context.DeadlineExceeded):
		kind = "timeout"
	case errors.As(err, &cert), errors.As(err, &authority), errors.As(err, &hostname), errors.As(err, &invalidCert):
		kind = "certificate_verification_failed"
	case errors.As(err, &dns):
		kind = "dns_resolution_failed"
	case errors.As(err, &pg) && (pg.Code == "28P01" || pg.Code == "28000"):
		kind = "authentication_failed"
	case errors.As(err, &network) && network.Timeout():
		kind = "timeout"
	}
	return &Failure{Kind: kind}
}

type Pool struct {
	pool        *pgxpool.Pool
	pingTimeout time.Duration
}

func Open(ctx context.Context, c Config) (*Pool, error) {
	if !c.Enabled || c.pool == nil {
		return nil, &Failure{Kind: "not_configured"}
	}
	if err := rejectAmbient(os.Getenv); err != nil {
		return nil, err
	}
	pc := c.pool.Copy()
	t := pc.ConnConfig.TLSConfig
	if t == nil || t.InsecureSkipVerify || t.ServerName != pc.ConnConfig.Host || t.RootCAs == nil || t.MinVersion < tls.VersionTLS12 || len(pc.ConnConfig.Fallbacks) != 0 {
		return nil, &Failure{Kind: "invalid_tls_policy"}
	}
	// Verify the actual established client transport, not just sslmode text.
	pc.ConnConfig.AfterNetConnect = func(ctx context.Context, cfg *pgconn.Config, conn net.Conn) (net.Conn, error) {
		secure, ok := conn.(*tls.Conn)
		if !ok {
			return conn, &Failure{Kind: "certificate_verification_failed"}
		}
		// pgx starts TLS lazily: finish the handshake before inspecting its state.
		// Preserve conn on errors so pgx can close the failed transport safely.
		if err := secure.HandshakeContext(ctx); err != nil {
			return conn, err
		}
		if !secure.ConnectionState().HandshakeComplete || len(secure.ConnectionState().VerifiedChains) == 0 {
			return conn, &Failure{Kind: "certificate_verification_failed"}
		}
		return conn, nil
	}
	raw, err := pgxpool.NewWithConfig(ctx, pc)
	if err != nil {
		return nil, Sanitize(err, "initialization_failed")
	}
	p := &Pool{pool: raw, pingTimeout: c.PingTimeout}
	connectCtx, cancel := context.WithTimeout(ctx, c.ConnectTimeout)
	conn, err := raw.Acquire(connectCtx)
	cancel()
	if err != nil {
		raw.Close()
		return nil, Sanitize(err, "connection_failed")
	}
	pingCtx, stop := context.WithTimeout(ctx, c.PingTimeout)
	err = conn.Ping(pingCtx)
	stop()
	conn.Release()
	if err != nil {
		raw.Close()
		return nil, Sanitize(err, "connection_failed")
	}
	return p, nil
}

func (p *Pool) Ping(ctx context.Context) error {
	bounded, cancel := context.WithTimeout(ctx, p.pingTimeout)
	defer cancel()
	return Sanitize(p.pool.Ping(bounded), "connection_failed")
}

// Acquire is intended for scoped operations; callers must always Release.
func (p *Pool) Acquire(ctx context.Context) (*pgxpool.Conn, error) {
	conn, err := p.pool.Acquire(ctx)
	return conn, Sanitize(err, "connection_failed")
}

func (p *Pool) Close(ctx context.Context) error {
	done := make(chan struct{})
	go func() { p.pool.Close(); close(done) }()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return &Failure{Kind: "shutdown_timeout"}
	}
}

// Diagnostic uses one physical connection for SELECT 1 and its TLS state.
func (p *Pool) Diagnostic(ctx context.Context) (bool, error) {
	bounded, cancel := context.WithTimeout(ctx, p.pingTimeout)
	defer cancel()
	conn, err := p.Acquire(bounded)
	if err != nil {
		return false, err
	}
	defer conn.Release()
	var value int
	if err := conn.QueryRow(bounded, "SELECT 1").Scan(&value); err != nil {
		return false, Sanitize(err, "query_failed")
	}
	if value != 1 {
		return false, &Failure{Kind: "unexpected_query_result"}
	}
	secure, ok := conn.Conn().PgConn().Conn().(*tls.Conn)
	if !ok {
		return false, &Failure{Kind: "invalid_tls_transport"}
	}
	state := secure.ConnectionState()
	return state.HandshakeComplete && len(state.VerifiedChains) > 0, nil
}
