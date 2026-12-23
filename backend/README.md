# ReserveNa Go backend

Go 1.27.5, Chi v5.5.0 and pgx/v5 v5.13.0 power the API and certificate-verified connectivity. Commit 04 adds the private application schema, Goose v3.30.2 migrations and sqlc 1.31.1 pgx bindings. Commit 05 adds asymmetric verification via golang-jwt/jwt/v5 5.4.0, identity synchronization and scoped membership reads. See [authentication](../docs/authentication.md) for settings and API behavior. See the [schema](../docs/database.md) and [migration/role runbook](../docs/database-migrations.md).

Read [database connectivity](../docs/database-connectivity.md) for the authoritative Session Pooler/TLS configuration, pool limits, environment precedence, diagnostic procedure, isolated test safeguards and hosted verification blockers. Hosted verification has not run; the exposed credential must not be reused. Default development explicitly disables database support and needs no credentials. Production/staging requires secure enabled connectivity.

Production commands are cmd/api and cmd/dbcheck. The integration build tag adds cmd/migrate-local and the fixture generator for disposable databases. Query input lives in database/queries and generated pgx bindings in internal/platform/database/sqlc.

From this directory, native development: set HTTP_PORT=18080 in the environment, then `go run ./cmd/api`. Go does not load .env files automatically. [.env.example](.env.example) lists current settings; [.env.database.example](.env.database.example) is a blank opt-in template, never a working credential. Existing frontend Docker/native startup and hot reload are documented in [README](../README.md).

Verification: `go mod tidy`, `go mod verify`, `go vet ./...`, `go test ./...`, `go test -race ./...`; format with `gofmt -w .` and require `gofmt -l .` to be empty. `go fmt ./...` alone does not include the build-tagged fixture command, so verify every Go file. Build both `go build -o bin/reservena-api ./cmd/api` and `go build -o bin/reservena-dbcheck ./cmd/dbcheck`. No generated binaries belong in Git.

When native Go is unavailable, this PowerShell command from the repository root runs the verified Linux toolchain, including race detection, without global installations:

```powershell
docker run --rm --mount "type=bind,source=${PWD}/backend,target=/app" -w /app golang:1.27.5-bookworm sh -c 'go mod tidy && go mod verify && gofmt -w . && gofmt -l . > /tmp/gofmt-files && test ! -s /tmp/gofmt-files && go vet ./... && go test ./... && go test -race ./... && go build -o /tmp/reservena-api ./cmd/api && go build -o /tmp/reservena-dbcheck ./cmd/dbcheck'
```

Run bash backend/scripts/test-integration.sh from the root using Git Bash on Windows. It verifies migration status, fresh apply, repeat apply, rollback, reapplication and race-enabled tests in a disposable database. The runner builds cmd/migrate-local and testsupport. Use bash backend/scripts/sqlc.sh generate to regenerate bindings and bash backend/scripts/sqlc.sh check to verify drift.

GET /api/v1/health remains liveness 200 independently of database availability. GET /api/v1/ready is 200 only when a bounded database ping succeeds; disabled development returns problem 503/database_disabled, and enabled outages return problem 503/not_ready. Main wires one pool, verifies startup, drains HTTP and then closes the pool within a bounded wait. Pool.Close reports shutdown_timeout if a future caller retains a lease; every acquisition must be released. API sessions default to read-only. Only validated profile synchronization opens a scoped write transaction. Startup does not invoke migrations. Runtime role restrictions are verified locally, with hosted grants pending.

`go run ./cmd/dbcheck` loads the full validated configuration, connects, executes SELECT 1 and inspects actual client TLS state. It never prints DSNs, project identifiers, certificate contents or driver errors. Configuration says what policy is required; successful transport/query checks establish what actually happened. The Compose healthcheck subcommand probes the API's internal 8080 liveness port and does not imply database readiness.
