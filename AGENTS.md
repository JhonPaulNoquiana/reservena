# ReserveNa engineering instructions

## Scope and source of truth

ReserveNa is a commercial multi-tenant reservation SaaS for Cebu City food businesses. Read [requirements](docs/requirements.md), [architecture](docs/architecture.md), [UI.md](UI.md) for UI/UX, and the affected domain documents first. Commit 04 adds the [schema](docs/database.md), Goose migrations, sqlc bindings and [isolated role/integrity verification](docs/database-migrations.md) to the Commit 03 TLS connection foundation. Hosted verification is blocked pending owner-confirmed rotation, official CA and explicit authorization. Commit 05 adds [identity, membership authorization and Auth pages](docs/authentication.md). Business workflows remain planned. Follow the currently authorized milestone only; the [roadmap](docs/roadmap.md) does not authorize executing subsequent commits.

## Architecture and conventions

- Preserve the React/Vite/strict TypeScript frontend and Go/Chi/pgx/v5/sqlc/Goose modular monolith plan. Choose verified compatible stable versions when installing is authorized.
- Go is the authoritative layer for pricing, availability, authorization, reservation transitions and payment review. No direct browser writes to protected business tables.
- Keep HTTP transport, domain policy and persistence separate, without unnecessary interfaces or services. Use tenant-qualified parameterized SQL and short explicit transactions.
- Use integer centavos for PHP money, bounded integer quantities, UTC `timestamptz` for instants, and IANA timezones for schedules. Never calculate money with floating point.
- Follow [business-rules.md](docs/business-rules.md) for state transitions and [database.md](docs/database.md) for lock ordering and invariant enforcement. Update cross-document contracts with behavior changes.
- For UI implementation, follow applicable installed skills and create/maintain DESIGN.md before building. No design-generation workflow is needed for documentation-only work.

## Security and prohibited shortcuts

- Deny by default; verify Supabase JWT signatures and claims, then load active business memberships from the database. Client business IDs and role claims confer no permissions.
- Never disable RLS, weaken checks, use a superuser as the runtime database role, or expose storage credentials to make tests pass.
- Never auto-verify payment proofs, reclaim capacity outside the reservation transaction, trust client prices, or use a read-then-insert availability check without database protection.
- Use private proof storage, scoped short-lived signed URLs, hashed guest tokens, redacted logs, and auditable privileged mutations.
- Never commit secrets or real customer data. `prompts/` contains a supplied credential and must remain ignored and unchanged. Never force-add it; report exposure without printing the secret. Rotation is an account-owner action, not an instruction to access an external service.
- Do not install dependencies, generate scaffolds, run migrations, modify external databases, provision cloud resources, or deploy without authorization for that milestone. Never retry a previously blocked recursive staging cleanup or bypass hooks/trust controls.

## Verification and commit discipline

Frontend commands (in `frontend/`): `npm ci`, `npm run format:check`, `npm run lint`, `npm run typecheck`, `npm run test:run`, `npm run build`. Production builds require an HTTPS API URL, Supabase origin and publishable key. Offline build checks use the synthetic values in CI. Use `npm run format` to apply formatting. Backend commands (in `backend/`): `go mod tidy`, `go mod verify`, `go fmt ./...`, `go vet ./...`, `go test ./...`, `go test -race ./...`, `go build -o bin/reservena-api ./cmd/api`; verify `gofmt -l .` is empty. Use the pinned Go Docker image when the host toolchain is absent. See [deployment](docs/deployment.md) for Windows/Docker commands and port overrides. `GET /api/v1/health` proves liveness only; `GET /api/v1/ready` checks configured database connectivity. Default disabled development is explicitly not ready. Auth is disabled in default development. Use verified signing fixtures and the disposable database for authorization checks. Read [database-connectivity.md](docs/database-connectivity.md) before connection changes. Run `bash backend/scripts/test-integration.sh` for isolated race-enabled TLS tests; never supply a hosted test target. Build cmd/api and cmd/dbcheck. The integration image builds the tagged cmd/migrate-local and testsupport commands. Run bash backend/scripts/sqlc.sh check for generated-code drift. Check `gofmt -l .` across build-tagged test support too.

Use the smallest relevant checks that establish correctness. Backend changes require meaningful unit/integration coverage, including tenant boundaries, concurrency, rollback and idempotency. Frontend changes require lint/types/tests/build and actual browser checks of the changed flows, responsive widths (375, 390, 768, 1024, 1280, 1440, 1920), keyboard behavior, console and request failures. Document skipped/unavailable checks honestly; do not claim a full WCAG audit from focused checks.

For documentation, check links, consistent terminology, Mermaid syntax, secret exclusions and `git diff --check`. Inspect status and the candidate changes before reporting completion. Keep scoped Conventional Commits; do not automatically commit, push, rewrite history, delete branches, or move to the next milestone. Never claim implemented behavior based solely on a plan.
