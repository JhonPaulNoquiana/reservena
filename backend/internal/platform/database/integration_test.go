//go:build integration

package database_test

import (
	"context"
	"crypto/rand"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/config"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/database"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/httpserver"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/testsupport"
)

func fixture(t *testing.T) (database.Config, map[string]string) {
	t.Helper()
	if os.Getenv("RESERVENA_INTEGRATION") != "isolated-compose" {
		t.Fatal("integration tests require the dedicated isolated Compose environment")
	}
	password, err := os.ReadFile("/fixtures/password")
	if err != nil {
		t.Fatal("isolated credentials are not available")
	}
	u := url.URL{Scheme: "postgresql", Host: "postgres-test:5432", Path: "/reservena_isolated_test", User: url.UserPassword("reservena_test", strings.TrimSpace(string(password))), RawQuery: "sslmode=verify-full"}
	values := map[string]string{"DATABASE_ENABLED": "true", "DATABASE_URL": u.String(), "DATABASE_SSL_ROOT_CERT": "/fixtures/ca.crt", "DATABASE_ALLOWED_HOST": "postgres-test", "DATABASE_CONNECTION_MODE": "direct", "DATABASE_PING_TIMEOUT": "500ms", "DATABASE_CONNECT_TIMEOUT": "2s"}
	c, err := database.Load(func(k string) string { return values[k] }, "test")
	if err != nil {
		t.Fatal(err)
	}
	return c, values
}

func open(t *testing.T, c database.Config) *database.Pool {
	t.Helper()
	p, err := database.Open(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := p.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	return p
}

func reload(t *testing.T, values map[string]string) database.Config {
	t.Helper()
	c, err := database.Load(func(k string) string { return values[k] }, "test")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestIntegrationPoolQueryAndRelease(t *testing.T) {
	c, values := fixture(t)
	values["DATABASE_MAX_CONNS"] = "1"
	c = reload(t, values)
	p := open(t, c)
	if err := p.Ping(context.Background()); err != nil {
		t.Fatal(err)
	}
	verified, err := p.Diagnostic(context.Background())
	if err != nil || !verified {
		t.Fatal("SELECT 1 or actual verified TLS failed")
	}
	conn, err := p.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	pid := conn.Conn().PgConn().PID()
	conn.Release()
	conn, err = p.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if conn.Conn().PgConn().PID() != pid {
		t.Fatal("connection was not reused")
	}
}

func TestIntegrationCancellationAndQueryTimeout(t *testing.T) {
	c, _ := fixture(t)
	p := open(t, c)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := p.Acquire(ctx); err == nil {
		t.Fatal("cancelled acquisition succeeded")
	}
	conn, err := p.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	ctx, cancel = context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err = conn.Exec(ctx, "SELECT pg_sleep(1)")
	if err == nil || database.Sanitize(err, "query_failed").Error() != "database: timeout" {
		t.Fatal("bounded query did not time out")
	}
}

func TestIntegrationAuthenticationAndConnectTimeout(t *testing.T) {
	c, values := fixture(t)
	u, _ := url.Parse(values["DATABASE_URL"])
	u.User = url.UserPassword("reservena_test", rand.Text())
	values["DATABASE_URL"] = u.String()
	if _, err := database.Open(context.Background(), reload(t, values)); err == nil || err.Error() != "database: authentication_failed" {
		t.Fatalf("authentication failure was not classified safely: %v", err)
	}
	c = database.WithTestDial(c, func(ctx context.Context, network, address string) (net.Conn, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	if _, err := database.Open(ctx, c); err == nil || err.Error() != "database: timeout" {
		t.Fatal("connect timeout not enforced")
	}
}

func TestIntegrationRejectsWrongCAAndHostname(t *testing.T) {
	_, values := fixture(t)
	dir := t.TempDir()
	if err := testsupport.Certificates(dir, "untrusted-test"); err != nil {
		t.Fatal(err)
	}
	values["DATABASE_SSL_ROOT_CERT"] = filepath.Join(dir, "ca.crt")
	if _, err := database.Open(context.Background(), reload(t, values)); err == nil || err.Error() != "database: certificate_verification_failed" {
		t.Fatalf("untrusted server certificate not rejected: %v", err)
	}
	values["DATABASE_SSL_ROOT_CERT"] = "/fixtures/ca.crt"
	u, _ := url.Parse(values["DATABASE_URL"])
	u.Host = "localhost:5432"
	values["DATABASE_URL"] = u.String()
	values["DATABASE_ALLOWED_HOST"] = "localhost"
	c := database.WithTestDial(reload(t, values), func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", "postgres-test:5432")
	})
	if _, err := database.Open(context.Background(), c); err == nil || err.Error() != "database: certificate_verification_failed" {
		t.Fatalf("hostname mismatch not rejected: %v", err)
	}
}

func TestIntegrationConcurrentChecksAndShutdown(t *testing.T) {
	c, _ := fixture(t)
	p := open(t, c)
	var wg sync.WaitGroup
	for range 24 {
		wg.Go(func() {
			if err := p.Ping(context.Background()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	lease, err := p.Acquire(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	short, cancelShort := context.WithTimeout(context.Background(), 20*time.Millisecond)
	err = p.Close(short)
	cancelShort()
	if err == nil || err.Error() != "database: shutdown_timeout" {
		lease.Release()
		t.Fatal("retained lease did not bound shutdown waiting")
	}
	lease.Release()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := p.Close(ctx); err != nil {
		t.Fatal(err)
	}
	if err := p.Ping(context.Background()); err == nil {
		t.Fatal("closed pool accepted work")
	}
}

func TestIntegrationReadinessOutageRecoveryAndLiveness(t *testing.T) {
	c, values := fixture(t)
	gate := newGate(t)
	c = database.WithTestDial(c, func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", gate.listener.Addr().String())
	})
	p := open(t, c)
	app, err := config.Load(func(k string) string { return values[k] })
	if err != nil {
		t.Fatal(err)
	}
	handler := httpserver.Router(app, slog.New(slog.NewJSONHandler(io.Discard, nil)), p.Ping)
	request := func(path string) int {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Header().Get("Cache-Control") != "no-store" {
			t.Error("cache protection missing")
		}
		return w.Code
	}
	if request("/api/v1/ready") != 200 {
		t.Fatal("real-database readiness failed")
	}
	gate.outage(true)
	if request("/api/v1/ready") != 503 || request("/api/v1/health") != 200 {
		t.Fatal("outage did not separate readiness from liveness")
	}
	gate.outage(false)
	deadline := time.Now().Add(3 * time.Second)
	for request("/api/v1/ready") != 200 {
		if time.Now().After(deadline) {
			t.Fatal("readiness did not recover")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if request("/api/v1/health") != 200 {
		t.Fatal("liveness regressed")
	}
}

func TestIntegrationDiagnosticCommand(t *testing.T) {
	_, values := fixture(t)
	cmd := exec.Command("/usr/local/bin/reservena-dbcheck")
	cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin", "APP_ENV=test"}
	for key, value := range values {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("diagnostic command failed (output withheld): %v", err)
	}
	if !strings.Contains(string(output), "Read-only query: successful") || !strings.Contains(string(output), "Client TLS certificate and hostname verification: successful") {
		t.Fatal("diagnostic output was incomplete")
	}
	u, _ := url.Parse(values["DATABASE_URL"])
	password, _ := u.User.Password()
	if strings.Contains(string(output), password) || strings.Contains(string(output), u.Hostname()) {
		t.Fatal("diagnostics leaked connection details")
	}
	cmd = exec.Command("/usr/local/bin/reservena-dbcheck")
	cmd.Env = []string{"APP_ENV=test", "DATABASE_ENABLED=false"}
	if err := cmd.Run(); err == nil {
		t.Fatal("disabled diagnostic command exited successfully")
	}
}

func TestIntegrationAPILifecycle(t *testing.T) {
	_, values := fixture(t)
	cmd := exec.Command("/usr/local/bin/reservena-api")
	cmd.Env = []string{"PATH=/usr/local/bin:/usr/bin:/bin", "APP_ENV=test", "HTTP_HOST=127.0.0.1", "HTTP_PORT=18081", "HTTP_SHUTDOWN_TIMEOUT=1s"}
	for k, v := range values {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	// Use a file rather than a concurrently read buffer while slog is writing.
	log, err := os.CreateTemp(t.TempDir(), "api-log")
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	cmd.Stdout = log
	cmd.Stderr = log
	if err := cmd.Start(); err != nil {
		t.Fatal("API process could not start")
	}
	stopped := false
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t.Cleanup(func() {
		if !stopped {
			cmd.Process.Kill()
			<-done
		}
	})
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(5 * time.Second)
	for {
		res, err := client.Get("http://127.0.0.1:18081/api/v1/ready")
		if err == nil {
			res.Body.Close()
			if res.StatusCode == 200 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("API failed to become ready against isolated TLS database")
		}
		time.Sleep(20 * time.Millisecond)
	}
	res, err := client.Get("http://127.0.0.1:18081/api/v1/health")
	if err != nil {
		t.Fatal("API liveness failed")
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		t.Fatal("API liveness response was incompatible")
	}
	client.CloseIdleConnections()
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal("could not request shutdown")
	}
	select {
	case err := <-done:
		stopped = true
		if err != nil {
			t.Fatal("API did not shut down cleanly")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("API shutdown exceeded its bound")
	}
	data, err := os.ReadFile(log.Name())
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(values["DATABASE_URL"])
	password, _ := u.User.Password()
	if strings.Contains(string(data), password) || strings.Contains(string(data), u.Hostname()) {
		t.Fatal("API logs leaked database configuration")
	}
	t.Log("Actual API process: liveness 200, database readiness 200, SIGTERM exit 0; logs redacted.")
}

// gate severs real database transports and rejects new ones during an outage.
// Its sole upstream is the approved isolated Compose service; no Docker socket.
type gate struct {
	listener    net.Listener
	mu          sync.Mutex
	offline     bool
	connections []net.Conn
	wg          sync.WaitGroup
}

func newGate(t *testing.T) *gate {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	g := &gate{listener: l}
	g.wg.Go(func() {
		for {
			client, err := l.Accept()
			if err != nil {
				return
			}
			g.mu.Lock()
			if g.offline {
				g.mu.Unlock()
				client.Close()
				continue
			}
			g.mu.Unlock()
			upstream, err := net.DialTimeout("tcp", "postgres-test:5432", time.Second)
			if err != nil {
				client.Close()
				continue
			}
			g.mu.Lock()
			if g.offline {
				g.mu.Unlock()
				client.Close()
				upstream.Close()
				continue
			}
			g.connections = append(g.connections, client, upstream)
			g.mu.Unlock()
			g.wg.Go(func() {
				defer client.Close()
				defer upstream.Close()
				done := make(chan struct{})
				go func() { io.Copy(upstream, client); upstream.Close(); close(done) }()
				io.Copy(client, upstream)
				client.Close()
				<-done
			})
		}
	})
	t.Cleanup(func() { l.Close(); g.outage(true); g.wg.Wait() })
	return g
}
func (g *gate) outage(offline bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.offline = offline
	if offline {
		for _, c := range g.connections {
			c.Close()
		}
		g.connections = nil
	}
}
