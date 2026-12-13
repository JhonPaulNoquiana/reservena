# ReserveNa Go API

Commit 02 implements one public liveness endpoint, configuration, HTTP middleware and graceful shutdown. No database/Goose/sqlc/pgx/Auth/tenant packages or speculative empty domain directories exist.

Module: `github.com/JhonPaulNoquiana/reservena/backend`. Go 1.27.5; only external dependency: Chi v5.5.0. Versions are recorded in go.mod/go.sum. Packages are `cmd/api`, `internal/health`, and `internal/platform/{config,httpserver,middleware,response}`. Database code belongs to a future milestone.

From this directory: `go run ./cmd/api`. Configuration reads the process environment; see [.env.example](.env.example). Defaults are nonsecret development values. APP_ENV supports development/test/staging/production; staging and production require explicit HTTPS CORS origins. HTTP durations must be positive and <=5 minutes; header timeout cannot exceed read timeout. Ports must be 1?65535. APP_NAME is a safe public service identifier; use the default `reservena-api` for this frontend.

Run `go mod tidy`, `go mod verify`, `go fmt ./...`, `gofmt -l .` (must be empty), `go vet ./...`, `go test ./...`, `go test -race ./...`, `go build -o bin/reservena-api ./cmd/api`.

If Go is absent, this exact PowerShell command from the repository root runs the Linux toolchain and race detector without installing anything on the host:

```powershell
docker run --rm --mount "type=bind,source=${PWD}/backend,target=/app" -w /app golang:1.27.5-bookworm sh -c 'go mod tidy && go mod verify && go fmt ./... && gofmt -l . > /tmp/gofmt-files && test ! -s /tmp/gofmt-files && go vet ./... && go test ./... && go test -race ./... && go build -o /tmp/reservena-api ./cmd/api'
```

The container's /tmp build output is temporary and is not executed. The Compose runtime binary lives on its executable build-cache volume, preserving the no-exec temporary filesystem. Docker Compose startup and hot reload are documented in [deployment](../docs/deployment.md). The API `healthcheck` subcommand probes loopback port 8080, the fixed Compose internal port; it is intended for this development container only.

HTTP tests cover liveness JSON/cache/security headers, unknown routes, 405/Allow, CORS, request IDs/redaction, panic recovery, body limits and shutdown. No real credentials or hosted services are involved. Request logs contain route patterns, not raw paths/query strings, bodies, authorization/cookie headers or forwarded IP values.
