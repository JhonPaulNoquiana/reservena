//go:build integration

package isolated

import (
	"context"
	"errors"
	"net/url"
	"os"
	"regexp"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/database"
	"github.com/jackc/pgx/v5"
)

const FixtureDB = "reservena_isolated_test"

// ConnectIsolated accepts named fixture identities only. There is no external DSN.
func ConnectIsolated(ctx context.Context, identity string) (*pgx.Conn, error) {
	if os.Getenv("RESERVENA_INTEGRATION") != "isolated-compose" {
		return nil, errors.New("isolated Compose opt-in required")
	}
	user, file := "reservena_"+identity, "/fixtures/"+identity+"-password"
	switch identity {
	case "test":
		file = "/fixtures/password"
	case "migrator", "runtime", "diagnostic":
	default:
		return nil, errors.New("invalid fixture identity")
	}
	password, err := fixturePassword(file)
	if err != nil {
		return nil, err
	}
	for _, e := range os.Environ() {
		if len(e) >= 2 && e[:2] == "PG" {
			return nil, errors.New("ambient PostgreSQL settings are not allowed in the fixture")
		}
	}
	dsn := url.URL{Scheme: "postgresql", User: url.UserPassword(user, password), Host: "postgres-test:5432", Path: "/" + FixtureDB, RawQuery: "sslmode=verify-full&sslrootcert=%2Ffixtures%2Fca.crt&connect_timeout=3"}
	cfg, err := pgx.ParseConfig(dsn.String())
	if err != nil || cfg.TLSConfig == nil || cfg.TLSConfig.InsecureSkipVerify || cfg.TLSConfig.ServerName != "postgres-test" || len(cfg.Fallbacks) != 0 {
		return nil, errors.New("invalid isolated TLS fixture configuration")
	}
	if identity == "runtime" || identity == "diagnostic" {
		cfg.RuntimeParams["default_transaction_read_only"] = "on"
	}
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return nil, database.Sanitize(err, "fixture_connection_failed")
	}
	if err := CheckTarget(ctx, conn, user); err != nil {
		_ = conn.Close(ctx)
		return nil, err
	}
	return conn, nil
}

func CheckTarget(ctx context.Context, conn *pgx.Conn, expectedUser string) error {
	var name, user, marker string
	var tls bool
	err := conn.QueryRow(ctx, `SELECT current_database(), current_user,
	    coalesce(current_setting('reservena.isolated_fixture', true), ''),
	    coalesce((SELECT ssl FROM pg_catalog.pg_stat_ssl WHERE pid = pg_backend_pid()), false)`).Scan(&name, &user, &marker, &tls)
	if err != nil || name != FixtureDB || user != expectedUser || marker != "commit04" || !tls {
		return errors.New("isolated database identity, TLS or marker verification failed")
	}
	return nil
}

func fixturePassword(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil || !regexp.MustCompile(`^[A-Z2-7]{26}$`).Match(b) {
		return "", errors.New("isolated fixture password unavailable")
	}
	return string(b), nil
}

func BootstrapRoles(ctx context.Context, conn *pgx.Conn) error {
	if err := CheckTarget(ctx, conn, "reservena_test"); err != nil {
		return err
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return database.Sanitize(err, "fixture_bootstrap_failed")
	}
	defer tx.Rollback(ctx)
	for _, role := range []string{"migrator", "runtime", "diagnostic"} {
		password, err := fixturePassword("/fixtures/" + role + "-password")
		if err != nil {
			return err
		}
		// PostgreSQL DDL cannot bind a password. The fixture accepts only a
		// generated base32 value and never prints this statement or a raw error.
		_, err = tx.Exec(ctx, "CREATE ROLE reservena_"+role+" LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD '"+password+"'")
		if err != nil {
			return database.Sanitize(err, "fixture_role_creation_failed")
		}
	}
	_, err = tx.Exec(ctx, `REVOKE ALL ON DATABASE reservena_isolated_test FROM PUBLIC;
	    REVOKE ALL ON SCHEMA public FROM PUBLIC;
	    GRANT CONNECT ON DATABASE reservena_isolated_test TO reservena_migrator, reservena_runtime, reservena_diagnostic;
	    GRANT CREATE ON DATABASE reservena_isolated_test TO reservena_migrator;
	    CREATE SCHEMA reservena_migrations AUTHORIZATION reservena_migrator;
	    CREATE SCHEMA fixture_private;
	    CREATE TABLE fixture_private.sentinel(id integer PRIMARY KEY);`)
	if err != nil {
		return database.Sanitize(err, "fixture_privileges_failed")
	}
	return database.Sanitize(tx.Commit(ctx), "fixture_bootstrap_failed")
}
