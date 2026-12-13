# ReserveNa

**Book local. Book easy.**

Ayaw nag hulat, ReserveNa!

ReserveNa is a planned commercial B2B2C subscription reservation SaaS and future local business discovery marketplace for Cebu City, Philippines. Initial verticals are lechon, catering and food reservations. Currency is PHP; default business timezone is Asia/Manila. The product aims to make local bookings easier through business booking pages, controlled capacity, guest tracking and manual payment verification. Future payments go directly to business GCash/Maya accounts; the MVP will not hold or transfer funds.

## Current implementation: Commit 03 (local; hosted verification blocked)

Implemented: responsive branded React welcome page, routing/not-found/safe error states, development-only real backend connectivity and retry, validated public configuration and centralized cancellable/timeout-aware API client; Go liveness API, validated configuration, structured logs, request IDs, CORS/security/recovery middleware and graceful shutdown; automated tests, reproducible lockfiles, two development containers and GitHub Actions verification configuration.

Commit 03 adds secure pgxpool connectivity, a read-only diagnostic command, separate readiness, strict certificate/hostname validation and isolated TLS PostgreSQL integration tests. Hosted Supabase was not accessed: rotation, official CA and owner authorization remain required. No application schema, migrations, Auth, Storage, tenant/business functionality, bookings, payments, marketplace listings or production deployment exists. The 20-commit [roadmap](docs/roadmap.md) remains intact; future work requires separate authorization. CI is configured but has not executed on GitHub in this task.

## Tools and dependencies

Use Node 24.x (>=24.13.0), npm 11.x, Go 1.27.5 and Docker Compose supporting `develop.watch` (2.32+). The verified containers pin Node 24.24.0 and Go 1.27.5 by tag and digest. Host verification used Node 24.13.0/npm 11.12.1 and containerized Go because the host has no Go installation. See the exact dependency inventory in [frontend/README.md](frontend/README.md) and [backend/README.md](backend/README.md).

React/Vite/strict TypeScript, Tailwind CSS v4, shadcn/ui, React Router, TanStack Query, React Hook Form, Zod, ESLint, Prettier, Vitest and React Testing Library form the frontend foundation. Go uses Chi, pgx/v5 5.13.0 and the standard library (with locked transitive dependencies). TypeScript 6.0.3 is selected instead of registry-latest 7 because the verified typescript-eslint release supports <6.1; this is a compatibility choice. sqlc, Goose migrations and provider Auth/Storage integrations remain future work.

## Local development

With Go installed, in one terminal:

```powershell
cd backend
$env:HTTP_PORT = '18080'
go run ./cmd/api
```

In another terminal:

```powershell
cd frontend
npm ci
$env:VITE_API_BASE_URL = 'http://localhost:18080/api/v1'
npm run dev
```

Open http://localhost:5173. The commands above use http://localhost:18080/api/v1/health. Native Go retains the configurable 8080 default when HTTP_PORT is not set; Compose defaults to host 18080/internal 8080. Development defaults require no environment files or credentials. The Go process reads environment variables, not .env files automatically. Frontend .env files are supported by Vite. Copy sanitized examples only when overrides are needed; never put private configuration in VITE variables.

Docker alternative, from the repository root:

```powershell
docker compose config --quiet
docker compose build
docker compose up -d
docker compose ps
docker compose logs --tail 30
docker compose down
```

Host port 8080 is occupied by an unrelated container, which is left untouched. Compose now defaults to 18080; these optional overrides select the same behavior:

```powershell
$env:BACKEND_PORT = '18080'
$env:VITE_API_BASE_URL = 'http://localhost:18080/api/v1'
docker compose up -d --build
```

The browser then calls http://localhost:18080/api/v1/health; the backend container still listens on 8080. Source/dependency mounts remain separate. Frontend HMR is enabled; use `docker compose up --watch` (foreground) for backend source-triggered restart. Ordinary `up -d` requires `docker compose restart backend` after Go edits. See [deployment](docs/deployment.md) for cache refresh, environment rules and troubleshooting.

## Verify and build

In frontend/:

```powershell
npm ci
npm run format:check
npm run lint
npm run typecheck
npm run test:run
$env:VITE_API_BASE_URL = 'https://api.example.invalid/api/v1'
npm run build
```

The example.invalid build value is non-routable and not a production deployment address. Production builds require an explicit HTTPS API URL and omit the development health panel. `npm run format` applies formatting. Tests use local mocks and need no credentials, internet or running API after dependencies are installed.

In backend/:

```powershell
go mod tidy
go mod verify
go fmt ./...
gofmt -l .
go vet ./...
go test ./...
go test -race ./...
go build -o bin/reservena-api ./cmd/api
```

Windows race detection requires a supported C compiler; Linux Docker is the verified alternative. See [backend/README.md](backend/README.md) for the exact container command. No generated binary belongs in Git.

## Database verification (isolated only)

See [database connectivity](docs/database-connectivity.md) for the enforced TLS policy, all environment variables, sanitized diagnostics and the future owner-authorized hosted procedure. Disabled development returns liveness 200 and readiness 503 with `database_disabled`; it does not claim a database connection. Production/staging requires secure connectivity.

From the root, run the complete isolated PostgreSQL suite (including race detection):

```powershell
& 'C:/Program Files/Git/bin/bash.exe' './backend/scripts/test-integration.sh'
```

The script generates ephemeral test credentials/certificates, publishes no database host port, uses an internal-only network and cleans up its own containers/fixture volume. It never accepts a hosted test URL. No application tables are created. `go run ./cmd/dbcheck` requires enabled secure settings and a rotated credential for any future hosted use; disabled mode intentionally exits nonzero. Never put a connection string in command arguments.

## Repository and documentation

```text
reservena/
  frontend/             # React app, tests, config and npm lockfile
    src/{app,components,features,layouts,lib,pages,routes,styles}/
    public/ tests/
  backend/              # Go module, Chi API and standard-library tests
    cmd/{api,dbcheck}/
    internal/health/
    internal/platform/{config,database,httpserver,middleware,response}/
  docs/                 # Requirements, architecture, database, API, security,
                        # business-rules, deployment and 20-commit roadmap
  .github/workflows/ci.yml
  compose.yaml          # Credential-free development
  compose.database.yaml # Opt-in certificate/env-file overlay
  compose.test.yaml     # Isolated TLS PostgreSQL tests
  DESIGN.md AGENTS.md UI.md
  .env.example .editorconfig .gitignore
  prompts/              # Original local prompts, ignored; never force-add
```

Read [requirements](docs/requirements.md), [architecture](docs/architecture.md), [database](docs/database.md), [API](docs/api.md), [security](docs/security.md), [business rules](docs/business-rules.md), [deployment](docs/deployment.md) and [roadmap](docs/roadmap.md). Follow [AGENTS.md](AGENTS.md), [UI.md](UI.md) and [DESIGN.md](DESIGN.md).

The original prompt contains a previously exposed database credential. It remains unchanged locally and excluded from Git. Rotate it before future use; ignoring a file does not revoke a credential. No command in this task uses that credential or accesses the hosted database.

Work one authorized milestone at a time, keep planned features explicit, run applicable checks and inspect candidate files. Use Conventional Commits; never automatically commit, push, deploy or change the Git remote.
