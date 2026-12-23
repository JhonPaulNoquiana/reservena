# PostgreSQL connectivity: Commit 03

## Scope and verification boundary

Implemented: pgx/v5 5.13.0, one pgxpool per API process, validated configuration, certificate/hostname verification, bounded startup and health checks, a redacted `dbcheck` command, independent liveness/readiness, isolated TLS PostgreSQL tests and CI configuration. [Commit 04](database-migrations.md) adds Goose, sqlc and roles to a separate isolated workflow.

**Hosted Supabase verification is BLOCKED:** the supplied password matches the previously exposed credential. It was not used. The owner selected local-only verification. Pooler metadata alone neither proves rotation nor authorizes a hosted connection. A newly rotated credential, the official project CA and explicit owner authorization are required before any future hosted check. No hosted connectivity or least-privilege enforcement is claimed.

## Connection mode and TLS

Session Pooler is the default intended hosted mode: copy its exact host, username, database and port **5432** from the owner's Dashboard → Connect → Session pooler. It preserves session semantics and prepared statements for the long-running Go process and works on IPv4 networks. Direct mode is supported only when `DATABASE_CONNECTION_MODE=direct` is explicitly selected with an approved direct endpoint on 5432. Transaction Pooler (6543) is not supported here; its transaction/session-state and prepared-statement behavior differs. Never infer a host from a region/project reference or silently switch modes. See [Supabase connection methods](https://supabase.com/docs/guides/database/connecting-to-postgres).

Use a URL in the Dashboard's documented format, with reserved password characters percent-encoded. The parser accepts a single PostgreSQL URL containing an explicit password, database path, port 5432 and **only** `sslmode=verify-full` as its URL query parameter. `DATABASE_ALLOWED_HOST` must independently match that one hostname. Session mode additionally requires the Dashboard pooler domain suffix `.pooler.supabase.com`; a direct endpoint requires explicit direct mode. Direct mode rejects that pooler suffix. No exact project host is guessed. Multihost lists, alternate-host options, service files, other URL options and weaker SSL modes are rejected. No real URL belongs in documentation or command arguments.

Download the official root certificate from the selected project's Dashboard → Database settings → SSL Configuration → Download Certificate. Check the selected project and official Dashboard origin; do not use an unofficial certificate source. Put the PEM in ignored local storage, outside Docker build contexts. A downloaded file alone does not enable verification: the application must use it. See [Supabase's certificate guidance](https://supabase.com/docs/guides/database/connecting-to-postgres#ssl).

The application validates a readable regular CA PEM file (<=1 MiB), uses its CA certificates as explicit trust roots, requires TLS >=1.2 and verifies the configured hostname. It rejects insecure effective settings, removes every fallback and completes the actual TLS handshake before authentication proceeds. No application option enables plaintext, InsecureSkipVerify, system-root fallback, alternate hosts or ambient client certificates. Even the isolated integration environment uses TLS.

## Configuration and precedence

The Go process reads its environment, never .env files automatically. `config.Load` delegates the database section to `database.Load`. Missing values receive documented defaults; explicitly invalid values fail startup rather than silently disabling connectivity. Boolean values are exactly `true` or `false`. Disabled development/test rejects leftover URL/host/certificate settings. Production and staging require `DATABASE_ENABLED=true` and a valid secure configuration.

| Setting | Default / validation |
| --- | --- |
| DATABASE_ENABLED | false in development/test; must be true in production/staging |
| DATABASE_CONNECTION_MODE | session; only session/direct supported |
| DATABASE_URL | required when enabled; encoded URL, explicit 5432, sslmode=verify-full only |
| DATABASE_ALLOWED_HOST | required when enabled; exact single approved URL hostname |
| DATABASE_SSL_ROOT_CERT | required readable PEM file when enabled |
| DATABASE_MAX_CONNS | 5; integer 1–100 |
| DATABASE_MIN_CONNS | 0; integer 0–100, never above maximum |
| DATABASE_CONNECT_TIMEOUT | 5s; positive, <=1m |
| DATABASE_PING_TIMEOUT | 3s; positive, <=30s |
| DATABASE_MAX_CONN_LIFETIME | 30m; positive, <=24h |
| DATABASE_MAX_CONN_IDLE_TIME | 5m; positive, <=24h |
| DATABASE_HEALTH_CHECK_PERIOD | 1m; positive, <=1h |

These limits are conservative per-process defaults, not a production capacity guarantee. Multiply maximum connections by replicas and reserve provider capacity for administration and future migrations. Do not assume min=0 means startup needs no connection: startup explicitly acquires and verifies one.

Precedence is intentional:

1. Native execution uses the process's `DATABASE_*` environment; the application does not search local files or accept libpq defaults.
2. The default `compose.yaml` passes no database credentials. Database support stays disabled unless explicitly configured. `.env` at the repository root is for Compose interpolation, not an automatic Go environment source.
3. The opt-in `compose.database.yaml` overlay injects ignored `.local/database.env` using Compose `format: raw`; `$` and `#` are preserved instead of interpreted as interpolation. Explicit Compose `environment` fields override env_file fields; one-off `docker compose run -e` overrides also take precedence. Do not use those overrides to put real secrets in commands/history.
4. Enabled database configuration rejects all pgx-supported libpq environment inputs, including PGHOST/PGPORT/PGDATABASE/PGUSER/PGPASSWORD, pass/service files, SSL keys/root/modes, PGOPTIONS/PGAPPNAME/PGTZ, connection timeouts, session targets, protocol and TLS/authentication overrides. URL options cannot override validated host/TLS/pool policy. The effective policy is checked again before opening the pool.

Current sessions set `application_name=reservena-api`, UTC and `default_transaction_read_only=on`. This is the normal session default. Profile synchronization explicitly begins a write transaction with narrow insert privileges and a verified subject context. Other account operations use read-only transactions. See [authentication](authentication.md).

## Lifecycle, readiness and recovery

Startup order: validate configuration → construct pool once → bounded acquisition and ping → listen for HTTP. Acquisition is bounded by connect timeout; the subsequent ping has its own ping timeout. Failed initialization closes the pool. Enabled-but-unavailable databases prevent startup, including development; the application never silently switches to disabled mode. There are no infinite startup retries.

Normal readiness performs one bounded pool ping, without metadata/diagnostic queries, connection counts or infrastructure identifiers. pgxpool safely manages concurrent acquisition and stale connections; no extra worker or result cache is justified for current probe frequency. An outage produces 503 on readiness while liveness remains 200. Subsequent readiness checks can establish fresh connections after recovery; the isolated suite verifies this by severing and restoring the client network path.

SIGTERM cancels the application context, drains/closes HTTP within the configured bound, then closes the pool. Pool.Close accepts a context and bounds the caller's wait. If an operation improperly retains a lease beyond shutdown, closure continues waiting internally while the caller receives `shutdown_timeout`; current ping/diagnostic operations always release their bounded leases. Future repositories must defer Release for every acquisition. The process lifecycle is tested against the isolated TLS server.

`GET /api/v1/health` remains the Commit 02 liveness contract. `GET /api/v1/ready` returns 200 with `{ "data": { "status": "ready" }, "request_id": "..." }` only after a successful database check. Disabled development returns 503 problem JSON with `code=database_disabled`; enabled failures return 503 with `code=not_ready`. All responses are no-store and disclose no database details. See [API contract](api.md).

## Local startup and isolated verification

Default credential-free development, from the root:

```powershell
docker compose config --quiet
docker compose build
docker compose up -d
docker compose ps
```

Frontend: http://localhost:5173; API: http://localhost:18080/api/v1/health; disabled readiness: http://localhost:18080/api/v1/ready. Internal API port stays 8080. `BACKEND_PORT` remains configurable. The unrelated service on host 8080 must not be stopped. Existing frontend polling HMR and backend Compose-watch restart remain intact. Stop only ReserveNa with `docker compose down`.

Run the complete opt-in isolated suite from the root:

```powershell
& 'C:/Program Files/Git/bin/bash.exe' './backend/scripts/test-integration.sh'
```

On Linux/CI: `bash backend/scripts/test-integration.sh`. The script quietly validates `compose.test.yaml`, builds its pinned Go runner, starts a dedicated PostgreSQL 17.7 container, runs race-enabled tests and always tears down that project's containers, private network and fixture volume. Its internal-only network publishes no host ports. Random test credentials and a short-lived synthetic CA/server key are generated at runtime, never committed or embedded in images. No Docker socket is mounted. A separate initializer provisions only ephemeral files, not hosted resources.

The integration fixture constructs only `postgres-test:5432/reservena_isolated_test` with the generated identity and requires the isolated opt-in marker. It does not accept a test database URL or inherited host credentials. There is no path for a hosted Supabase URL to become a test target. Tests cover SELECT 1, verified TLS, reuse/acquire/release, cancellation/query/connect timeouts, authentication rejection, wrong CA, wrong hostname, concurrent checks, close, readiness outage/recovery, unchanged liveness, diagnostic output and the actual API process lifecycle. The schema suite also applies and rolls back migrations in the disposable fixture and tests profile synchronization and tenant context. The transport outage is simulated at the client network boundary, not by changing PostgreSQL settings or touching another service.

The CI `database-integration` job runs that same script without Supabase secrets. CI configuration is locally inspected; a GitHub run has not been performed in this task. Tests must never use a production or developer database.

## Future owner-authorized hosted diagnostic procedure

This procedure is documented only; **it was not executed**. First rotate the exposed password manually in the Dashboard and account for other affected clients. Save the newly encoded Session Pooler URL, exact allowed hostname and official CA using an approved ignored local secret mechanism. Never send the replacement password through chat.

Copy [backend/.env.database.example](../backend/.env.database.example) to ignored `.local/database.env`, filling it locally. The example contains no project identifiers or working credentials. Keep DATABASE_SSL_ROOT_CERT as the **container** path `/run/certs/supabase-ca.crt`; set DATABASE_CA_HOST_PATH in your shell to the exact Windows/local CA file path. The overlay mounts only that one file, read-only, with automatic source-directory creation disabled. It does not mount an entire credentials directory.

After explicit owner authorization for the selected project, run only the diagnostic command:

```powershell
$env:DATABASE_CA_HOST_PATH = 'C:/path/to/official-ca.crt'
docker compose -f compose.yaml -f compose.database.yaml config --quiet
docker compose -f compose.yaml -f compose.database.yaml run --rm --no-deps backend sh -c 'go build -o /cache/build/reservena-dbcheck ./cmd/dbcheck && exec /cache/build/reservena-dbcheck'
```

No credential appears in arguments. Do not print fully resolved Compose config, container environments, connection strings or certificate contents. The command loads the validated backend configuration, verifies startup connectivity and executes SELECT 1 on one connection, checking the actual TLS state before closing resources. Missing/disabled configuration, invalid CA/settings, TLS/DNS/authentication/timeout/query failures produce sanitized nonzero exits. Useful safe output distinguishes `TLS verification policy: enabled` from `Client TLS certificate and hostname verification: successful`.

For a Session Pooler, this proves **client-to-pooler** TLS only. PostgreSQL `pg_stat_ssl` would describe the pooler's separate database-side connection, not definitive client transport evidence. No claim about the provider's internal transport is made. Native `go run ./cmd/dbcheck` follows the same policy if the owner supplies the secure environment and a host-readable CA path.

## Identity strategy and remaining production gates

Use separate runtime, migration/administration and isolated-test identities. The Dashboard's elevated development identity, if later authorized for diagnostics, is not an acceptable production runtime identity. Commit 04 provisions and tests the roles, grants and RLS in the disposable TLS fixture. Hosted provisioning requires separate authorization. Before production, provision least privilege, approve connection budgets, validate provider/pooler behavior and CA rotation ownership, and verify actual hosted connectivity with newly rotated credentials.

Troubleshooting must use safe failure categories, never raw pgx errors. Missing/invalid settings and certificate files fail before network access. `certificate_verification_failed` requires fixing trust/hostname, not disabling TLS. Check the Dashboard values and percent-encoding after `authentication_failed`; check resolver/network after `dns_resolution_failed`/`timeout`. Never reuse the exposed credential or downgrade SSL to make a check pass. The tool cannot prove owner-managed password rotation; that remains an explicit human gate.
