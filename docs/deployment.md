# Development and deployment

## Implemented local environment

Default development remains frontend/backend only with database support disabled. A separate opt-in Compose file runs disposable TLS PostgreSQL for integration testing. No Redis, brokers or cloud resources are created. The API now has independent liveness/readiness. Hosted access remains blocked; production deployment and schema recovery are future work. See [database connectivity](database-connectivity.md) for the complete secure connection contract.

Prerequisites: Git, Node 24.x >=24.13.0/npm 11.x, Go 1.27.5 (or its Docker image), Docker Engine/Desktop and Compose >=2.32 for optional watch restart. Verification used Windows PowerShell, Node 24.13.0, npm 11.12.1, Docker Engine 29.3.1/Compose 5.1.1, and Linux Go 1.27.5 with race detection. Dev base images pin Node 24.24.0 and Go 1.27.5 with immutable digests. Docker images are development environments, not hardened production release images.

From the root:

```powershell
docker compose config --quiet
docker compose build
docker compose up -d
docker compose ps
docker compose logs --tail 30
# Stop only this project's temporary containers, retaining dependency caches:
docker compose down
```

Open http://localhost:5173 and inspect http://localhost:18080/api/v1/health. Host 8080 is occupied by an unrelated service; Compose now defaults to host 18080/internal 8080. Preserve that service. These optional overrides select the same ports:

```powershell
$env:BACKEND_PORT = '18080'
$env:VITE_API_BASE_URL = 'http://localhost:18080/api/v1'
docker compose config --quiet
docker compose up -d --build
```

Browser-facing URLs use localhost, never the internal Compose hostname `backend`. The backend container always listens on 8080; its HTTP healthcheck uses loopback. Ports are published on host loopback only. CORS defaults to exactly http://localhost:5173. If FRONTEND_PORT changes, update CORS_ALLOWED_ORIGINS as well. Access from 127.0.0.1 is a different origin; configure it explicitly or open localhost.

Source bind mounts are separate from the frontend node_modules volume and Go module/build cache volumes. Containers run without root, with read-only root filesystems, dropped capabilities and no-new-privileges. Backend source is mounted read-only and its executable is built on the writable build-cache volume, not the no-exec /tmp tmpfs. Frontend source mount is writable for Vite's temporary config/cache files. Healthchecks probe real HTTP endpoints; Vite's index check alone does not prove successful module compilation, so browser checks are mandatory.

Frontend HMR is available through `npm run dev`/Compose. Compose sets the Node-only DOCKER_WATCH_POLLING=true flag; Vite uses 250ms polling in that container to handle Windows bind mounts reliably. Native development keeps ordinary file events by default. This flag is never exposed as browser configuration. Backend hot restart is optional via `docker compose up --watch`; ordinary detached mode needs `docker compose restart backend` after edits. No third-party Go watch dependency is installed. After package-lock changes, rebuild the frontend image and synchronize the existing dependency volume using `docker compose run --rm --no-deps frontend npm ci`, then restart frontend. Building an image alone does not replace an existing named dependency volume. After Go edits, compilation is cached and occurs at startup. Stop all temporary verification services with `docker compose down`; never stop unrelated projects or delete their volumes.

## Implemented environment contract

The root [.env.example](../.env.example) lists only Compose interpolation inputs. The frontend [example](../frontend/.env.example) and backend [example](../backend/.env.example) list their current public/private process configuration. Real environment files are ignored. Go does not load .env automatically; export settings in the shell. Vite reads its frontend .env files and process variables. Production validation occurs during Vite build as well as application startup.

| Variables | Scope and validation |
| --- | --- |
| FRONTEND_PORT, BACKEND_PORT | Compose host port overrides, defaults 5173/18080; internal container ports stay fixed |
| VITE_API_BASE_URL | Only allowed VITE key; dev default http://localhost:8080/api/v1; explicit HTTPS URL required for non-development builds; no credentials/query/fragment |
| APP_NAME, APP_ENV | Safe lowercase public service identifier (default `reservena-api`); development/test/staging/production only |
| HTTP_HOST, HTTP_PORT | IP/localhost bind host; port 1?65535; development defaults 127.0.0.1:8080, Compose 0.0.0.0:8080 |
| HTTP_READ_TIMEOUT, HTTP_READ_HEADER_TIMEOUT | Defaults 10s/5s; header timeout cannot exceed read timeout |
| HTTP_WRITE_TIMEOUT, HTTP_IDLE_TIMEOUT, HTTP_SHUTDOWN_TIMEOUT | Defaults 15s/60s/10s; all duration settings must be >0 and <=5 minutes |
| CORS_ALLOWED_ORIGINS | Exact comma-separated HTTP(S) origins, no wildcard/credentials/path/query/fragment; staging/production requires explicit HTTPS origins |
| LOG_LEVEL | debug/info/warn/error; defaults info; slog JSON output excludes secrets/request bodies/query values |

Database settings now appear in the backend example and the blank opt-in database template. The [Auth configuration](authentication.md) uses a public frontend origin/key and an approved backend issuer. Storage, mail and payment integrations remain planned. Default development still requires no credential. An enabled production database requires a validated exact host, rotated credential and official CA, as described in the connectivity contract. The original credential-bearing prompt stays ignored and is never copied into images/build contexts.

## Database configuration and test environment

Use only DATABASE_* settings; ambient libpq settings and unapproved URL options are rejected. Production/staging requires secure connectivity. Pool defaults are max 5/min 0, connect 5s, ping 3s, lifetime 30m, idle 5m and health check 1m. Full precedence, bounds and failure handling are in [database-connectivity.md](database-connectivity.md).

The opt-in compose.database.yaml reads ignored .local/database.env in raw format and binds only DATABASE_CA_HOST_PATH to /run/certs/supabase-ca.crt, read-only, with source auto-creation disabled. The host and container paths differ deliberately. Do not print resolved Compose config or env-file contents. Do not run the hosted overlay until the owner confirms rotation, supplies the official CA and explicitly authorizes the read-only check. No real CA or hosted URL is included in this repository.

Run `bash backend/scripts/test-integration.sh` from the root (Windows: invoke through the installed Git Bash executable). It builds a pinned runner, generates random credentials/certificates, starts private TLS PostgreSQL on an internal network with no published port, verifies Goose apply/status/rollback/reapplication and runs schema and connectivity tests under the race detector, then removes its dedicated containers, network and fixture volume. It accepts no hosted database URL. The suite covers TLS negatives, query/acquisition/cancellation/timeouts, authentication, outage/recovery, diagnostics, process lifecycle, schema integrity, role permissions and concurrency. See the [migration runbook](database-migrations.md) for exact commands.

Liveness /api/v1/health remains 200 during database outages. Readiness /api/v1/ready is 200 only for a successful bounded ping; disabled default development is problem 503/database_disabled, and an enabled outage is problem 503/not_ready. Both routes are no-store. Default container healthchecks remain liveness-based and do not imply database readiness.

## Local verification and production build

Run the commands in [README](../README.md), [frontend README](../frontend/README.md) and [backend README](../backend/README.md). Tests use mocks/httptest and disposable in-process listeners, not hosted services. The frontend build uses example API and syntactic Supabase values from CI. Bundling does not make provider calls. Production builds remove the dev health module/indicator and do not poll liveness. Static hosting needs SPA route fallback, exact production CORS, HTTPS, CSP/security headers and actual API configuration; none is deployed by this milestone.

Troubleshooting: a Vite overlay means a module/build failure even if the container healthcheck is green; inspect browser and service logs and fix the import. Backend unavailable means connection/CORS/HTTP failure; timeout and invalid payloads are separate states and never displayed as connected. Confirm the expected service JSON, browser-facing URL and allowlisted origin. Unknown frontend URLs should render the not-found page and a working home link. For startup errors inspect redacted JSON logs, port availability and validated configuration. Do not weaken checks or reuse production secrets to make local startup pass.

## GitHub Actions (configured, not executed remotely)

[ci.yml](../.github/workflows/ci.yml) triggers on main pushes and PRs to main. Separate frontend/backend jobs use Node 24.24.0 and go.mod's Go 1.27.5, dependency caching, contents:read, timeouts and verified SHA-pinned official checkout/setup actions. Frontend runs npm ci, formatting, lint, typecheck, tests and build. Backend verifies/tidies modules, checks gofmt, runs vet/tests/race and builds outside source. The database-integration job checks sqlc drift and runs the isolated Goose and PostgreSQL race suite without hosted credentials. No deployment jobs are configured. Passing local equivalents is not evidence of a GitHub run.

## Future production environment and release gates

Proposed production topology: static frontend/CDN, Go API, managed Supabase PostgreSQL/Auth/private Storage and transactional email. Provider/region, plan, pooler compatibility, costs and credentials remain undecided; nothing has been provisioned. Business modules and a durable worker are future. Readiness now checks database connectivity only; schema compatibility remains future migration work. `/api/v1/health` proves process liveness only.

Before authorized production setup, require verified database/provider TLS, bounded pools/timeouts, exact Auth redirects/CORS, secret-manager ownership, private proof policies, safe file scanning and monitored backups. Use trusted proxy forwarding only; arbitrary X-Forwarded headers must never grant identity or IP trust. Configure HTTPS and browser CSP/security headers at static hosting/proxy, HSTS after TLS/hostname verification, redacted metrics/logs and alerts for API errors/latency, capacity conflicts, overdue holds, mail retries and storage growth. Current API security headers do not configure a separate static hosting provider.

Future CI work includes contract validation, dependency and secret checks, and relevant browser gates. Release sequence: staging checks/migrations, backup health/compatibility review, explicit release authorization, compatible schema expansion/API/worker/frontend rollout, smoke tests and monitoring. A passing PR never authorizes external migrations or deployment. Choose a release/rollback owner before production work.

## Future backup, recovery and rollback

Proposed RPO <=24 hours and RTO <=4 hours are targets requiring an approved plan and timed restore drill. Determine Supabase backup/PITR availability rather than assuming it. Verify Storage-object backup separately from database backup; inventory Auth configuration, migration versions, encryption keys and retention. Encrypt exports and restrict access.

Before launch and periodically: restore into an isolated authorized environment, restore object coverage, verify tenant/counter/payment integrity and guest tracking, reapply deletion tombstones, and record measured recovery times/gaps. Never test restoration against production.

On a bad release, pause unsafe new writes, preserve servicing of existing obligations, and redeploy a previously compatible immutable artifact. Prefer additive forward fixes to destructive down migrations. Production data restore needs explicit authorization, backup validation, data-loss assessment and reconciliation of reservations/payments; never silently reopen sold capacity. The local version-zero schema rollback is exercised only in the disposable database workflow.

Outstanding launch decisions: hosting/region, provider plan and pooling, mail, upload scanning/PDF policy, secret manager/rotation, on-call ownership, backup/object retention, privacy/financial deletion schedules and public cancellation/refund terms. None blocks this credential-free local bootstrap; all remain gates before their respective production features.
