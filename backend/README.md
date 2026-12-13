# ReserveNa Go backend

Commit 03 adds certificate-verified PostgreSQL connectivity to the existing Chi API. Module: `github.com/JhonPaulNoquiana/reservena/backend`; Go 1.27.5; Chi v5.5.0; pgx/v5 v5.13.0 with go.mod/go.sum pinning transitive dependencies. No ORM, schema, migration, role provisioning or business implementation exists. Goose/sqlc remain Commit 04.

Read [database connectivity](../docs/database-connectivity.md) for the authoritative Session Pooler/TLS configuration, pool limits, environment precedence, diagnostic procedure, isolated test safeguards and hosted verification blockers. Hosted verification has not run; the exposed credential must not be reused. Default development explicitly disables database support and needs no credentials. Production/staging requires secure enabled connectivity.

Packages: `cmd/api`, `cmd/dbcheck`, `internal/health` and `internal/platform/{config,database,httpserver,middleware,response}`. `internal/testsupport` and the integration-tagged `testsupport` fixture command generate synthetic short-lived test certificates/credentials only. No test secret is committed.

From this directory, native development: set HTTP_PORT=18080 in the environment, then `go run ./cmd/api`. Go does not load .env files automatically. [.env.example](.env.example) lists current settings; [.env.database.example](.env.database.example) is a blank opt-in template, never a working credential. Existing frontend Docker/native startup and hot reload are documented in [README](../README.md).

Verification: `go mod tidy`, `go mod verify`, `go vet ./...`, `go test ./...`, `go test -race ./...`; format with `gofmt -w .` and require `gofmt -l .` to be empty. `go fmt ./...` alone does not include the build-tagged fixture command, so verify every Go file. Build both `go build -o bin/reservena-api ./cmd/api` and `go build -o bin/reservena-dbcheck ./cmd/dbcheck`. No generated binaries belong in Git.

When native Go is unavailable, this PowerShell command from the repository root runs the verified Linux toolchain, including race detection, without global installations:

```powershell
docker run --rm --mount "type=bind,source=${PWD}/backend,target=/app" -w /app golang:1.27.5-bookworm sh -c 'go mod tidy && go mod verify && gofmt -w . && gofmt -l . > /tmp/gofmt-files && test ! -s /tmp/gofmt-files && go vet ./... && go test ./... && go test -race ./... && go build -o /tmp/reservena-api ./cmd/api && go build -o /tmp/reservena-dbcheck ./cmd/dbcheck'
```

Run the opt-in isolated suite from the root using `bash backend/scripts/test-integration.sh` (on Windows invoke the installed Git Bash executable as documented in the root README). It requires no Supabase credential and generates all test secrets at runtime. The test image is development-only; no PostgreSQL test port is published. Unit/default tests never require a database or internet once dependencies are installed.

GET /api/v1/health remains liveness 200 independently of database availability. GET /api/v1/ready is 200 only when a bounded database ping succeeds; disabled development returns problem 503/database_disabled, and enabled outages return problem 503/not_ready. Main wires one pool, verifies startup, drains HTTP and then closes the pool within a bounded wait. Pool.Close reports shutdown_timeout if a future caller retains a lease; every acquisition must be released. Runtime SQL defaults to read-only for this milestone; least-privilege roles remain a production gate, not an implemented claim.

`go run ./cmd/dbcheck` loads the full validated configuration, connects, executes SELECT 1 and inspects actual client TLS state. It never prints DSNs, project identifiers, certificate contents or driver errors. Configuration says what policy is required; successful transport/query checks establish what actually happened. The Compose healthcheck subcommand probes the API's internal 8080 liveness port and does not imply database readiness.
