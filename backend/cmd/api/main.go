package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/identity"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/authn"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/config"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/database"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/httpserver"
)

func main() {
	if len(os.Args) == 2 && os.Args[1] == "healthcheck" {
		client := &http.Client{Timeout: 2 * time.Second}
		res, err := client.Get("http://127.0.0.1:8080/api/v1/health")
		if err != nil {
			os.Exit(1)
		}
		if err := res.Body.Close(); err != nil || res.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}
	if err := run(); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("application_stopped", "error", err.Error())
		os.Exit(1)
	}
}

func run() (result error) {
	c, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: c.LogLevel}))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var check func(context.Context) error
	auth := identity.DisabledRoutes()
	if c.Database.Enabled {
		pool, err := database.Open(ctx, c.Database)
		if err != nil {
			return err
		}
		check = pool.Ping
		if c.Auth.Enabled {
			auth = identity.Routes(authn.NewVerifier(c.Auth), identity.NewStore(pool))
		}
		defer func() {
			closeCtx, cancel := context.WithTimeout(context.Background(), c.ShutdownTimeout)
			defer cancel()
			result = errors.Join(result, pool.Close(closeCtx))
		}()
	}
	listener, err := net.Listen("tcp", c.Address())
	if err != nil {
		return err
	}
	logger.Info("application_started", "service", c.AppName, "environment", c.Environment)
	if err := httpserver.Serve(ctx, httpserver.New(c, httpserver.RouterWithAuth(c, logger, check, auth)), listener, c); err != nil {
		return err
	}
	logger.Info("application_stopped")
	return nil
}
