//go:build integration

// migrate-local is built only into the isolated integration runner.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/testsupport/isolated"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: migrate-local bootstrap|status|up|down")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	err := run(ctx, os.Args[1])
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, action string) error {
	if action == "bootstrap" {
		conn, err := isolated.ConnectIsolated(ctx, "test")
		if err != nil {
			return err
		}
		defer conn.Close(ctx)
		return isolated.BootstrapRoles(ctx, conn)
	}
	if action != "status" && action != "up" && action != "down" {
		return errors.New("unsupported isolated migration action")
	}
	conn, err := isolated.ConnectIsolated(ctx, "migrator")
	if err != nil {
		return err
	}
	cfg := conn.Config()
	if err := conn.Close(ctx); err != nil {
		return errors.New("failed to close fixture target probe")
	}
	cfg.RuntimeParams["lock_timeout"] = "5s"
	cfg.RuntimeParams["statement_timeout"] = "15s"
	db := stdlib.OpenDB(*cfg, stdlib.OptionAfterConnect(func(ctx context.Context, c *pgx.Conn) error {
		return isolated.CheckTarget(ctx, c, "reservena_migrator")
	}))
	defer db.Close()
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return errors.New("could not configure migration lock")
	}
	p, err := goose.NewProvider(goose.DialectPostgres, db, os.DirFS("/app/database/migrations"),
		goose.WithTableName("reservena_migrations.goose_db_version"), goose.WithSessionLocker(locker),
		goose.WithSlog(slog.New(slog.NewTextHandler(io.Discard, nil))))
	if err != nil {
		return errors.New("invalid migration inventory")
	}
	switch action {
	case "up":
		results, err := p.Up(ctx)
		if err != nil {
			return migrationError("up", err)
		}
		fmt.Printf("Goose up applied %d migrations\n", len(results))
	case "down":
		results, err := p.DownTo(ctx, 0)
		if err != nil {
			return migrationError("down", err)
		}
		var exists bool
		err = db.QueryRowContext(ctx, "SELECT to_regnamespace('reservena') IS NOT NULL").Scan(&exists)
		if err != nil || exists {
			return errors.New("rollback left application schema objects")
		}
		fmt.Printf("Goose down removed %d migrations and the application schema\n", len(results))
	case "status":
		rows, err := p.Status(ctx)
		if err != nil {
			return migrationError("status", err)
		}
		for _, row := range rows {
			fmt.Printf("%d %s\n", row.Source.Version, row.State)
		}
	}
	return nil
}

// Report the SQLSTATE only, never raw SQL or driver details.
func migrationError(action string, err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return fmt.Errorf("Goose %s failed (SQLSTATE %s)", action, pgErr.Code)
	}
	return fmt.Errorf("Goose %s failed", action)
}
