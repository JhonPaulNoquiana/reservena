package httpserver

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/health"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/identity"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/config"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/middleware"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/response"
	"github.com/go-chi/chi/v5"
)

func Router(c config.Config, logger *slog.Logger, checks ...func(context.Context) error) http.Handler {
	var check func(context.Context) error
	if len(checks) > 0 {
		check = checks[0]
	}
	return RouterWithAuth(c, logger, check, identity.DisabledRoutes())
}

func RouterWithAuth(c config.Config, logger *slog.Logger, check func(context.Context) error, auth http.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Security, middleware.Observe(logger), middleware.Recover(logger), middleware.CORS(c.AllowedOrigins))
	r.Get("/api/v1/health", health.Handler(c.AppName))
	r.Get("/api/v1/ready", health.Readiness(check, c.Database.PingTimeout))
	r.Mount("/api/v1/auth", auth)
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "not_found", "The requested resource was not found.")
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		var allowed []string
		for _, method := range []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT", "TRACE"} {
			if r.Match(chi.NewRouteContext(), method, req.URL.Path) {
				allowed = append(allowed, method)
			}
		}
		w.Header().Set("Allow", strings.Join(allowed, ", "))
		response.Error(w, http.StatusMethodNotAllowed, "method_not_allowed", "This method is not supported for this resource.")
	})
	return r
}

func New(c config.Config, handler http.Handler) *http.Server {
	return &http.Server{Addr: c.Address(), Handler: handler, ReadTimeout: c.ReadTimeout, ReadHeaderTimeout: c.ReadHeaderTimeout, WriteTimeout: c.WriteTimeout, IdleTimeout: c.IdleTimeout, MaxHeaderBytes: 1 << 20}
}

func Serve(ctx context.Context, server *http.Server, listener net.Listener, c config.Config) error {
	server.BaseContext = func(net.Listener) context.Context { return ctx }
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err := <-done:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve HTTP: %w", err)
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), c.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			closeErr := server.Close()
			return errors.Join(fmt.Errorf("graceful shutdown: %w", err), closeErr)
		}
		err := <-done
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("shutdown HTTP: %w", err)
		}
		return nil
	}
}
