# Deployment and operations plan (not executed)

## Environments and proposed topology

Local: Vite dev server, Go API and worker, disposable PostgreSQL, local mail catcher and mocked Auth/Storage for unit tests; use a compatible local Supabase stack for provider integration tests when that milestone is authorized. Docker Compose definitions do not exist yet. Never point tests or local migrations at a real shared database.

Staging: isolated Supabase project and secret set, synthetic data, production-like TLS/routing/storage configuration. Production: static frontend hosting/CDN, a Go API/worker service, managed Supabase PostgreSQL/Auth/private Storage and transactional email provider. Keep the initial topology manageable for one developer; use one API instance until work claiming and shared rate limits are validated for scale. Choose hosting region/provider, costs, mail provider and supported PostgreSQL versions before provisioning; none are selected or created here.

## Environment variable inventory

[.env.example](../.env.example) contains placeholders only and has no runtime consumer yet. Future configuration validates required values on startup and rejects insecure production settings.

| Variables | Scope / rule |
| --- | --- |
| APP_ENV, HTTP_ADDR | Backend environment/listener; production behind trusted reverse proxy |
| PUBLIC_WEB_URL, PUBLIC_API_URL | Canonical URLs used in links; trusted configuration, never a client Host header |
| CORS_ALLOWED_ORIGINS | Exact origin allowlist; explicit local origins, HTTPS production origins |
| DEFAULT_BUSINESS_TIMEZONE, DEFAULT_CURRENCY | Asia/Manila and PHP defaults; per-business validated timezone |
| VITE_API_BASE_URL, VITE_SUPABASE_URL, VITE_SUPABASE_PUBLISHABLE_KEY | Public frontend values; Supabase public key grants no protected business access |
| DATABASE_URL | Private least-privilege runtime login; local sample disables TLS only for localhost |
| MIGRATION_DATABASE_URL | Separate private migration owner credential; release job only, never runtime frontend/service bundle |
| SUPABASE_URL, SUPABASE_JWT_ISSUER, SUPABASE_JWT_AUDIENCE, SUPABASE_JWKS_URL | Trusted backend provider identity and verification configuration |
| SUPABASE_SECRET_KEY, PAYMENT_PROOF_BUCKET | Backend private storage integration and bucket identifier; isolate elevated credential usage |
| SECRET_PAYLOAD_ENCRYPTION_KEY | Backend-only managed encryption key for short-lived guest-delivery/replay payloads; rotation and key IDs required |
| SMTP_HOST, SMTP_PORT, SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM | Backend mail transport; authenticated TLS in production, local catcher only in development |
| RESERVATION_HOLD_MINUTES, PAYMENT_REVIEW_HOURS | Proposed 30-minute /24-hour policy defaults; validated bounds and per-booking snapshots |
| GUEST_TRACKING_TTL_DAYS | Proposed 90 days after service end; requires retention approval |
| PAYMENT_PROOF_MAX_BYTES, SIGNED_URL_TTL_SECONDS | Proposed 5 MiB /120-second limits; backend enforcement |

Production PostgreSQL connections require certificate-verified TLS (`sslmode=verify-full` or equivalent validated provider configuration), bounded pgx pools, connect/query/idle-transaction timeouts and UTC sessions. Assess direct versus provider pooler endpoints against pgx prepared statements, sqlc, migrations and session/transaction-local settings before use. Never expose passwords in command arguments, logs or CI output.

## Proposed CI/CD and release gates

Pull requests: check formatting, Go lint/vet/tests, frontend lint/strict types/Vitest/build, OpenAPI validation and meaningful PostgreSQL integration tests on a disposable database. Include concurrency/tenant isolation tests, secret/dependency scanning and critical Playwright journeys. Documentation changes check links and Mermaid rendering/syntax. Pin approved tool/dependency versions during implementation; install no dependencies for Commit 01.

Use GitHub Actions least-privilege permissions, isolated fork jobs, protected environments and immutable build artifacts. Build once, promote the same artifact. Deployment and production migrations require explicit authorization and environment approval; neither this roadmap nor a passing PR grants it. No actual workflow exists in Commit 01.

Proposed release sequence: validate configuration/secret scan; run staging migration and integration tests; assess backup health and migration compatibility; obtain release authorization; expand schema if needed; deploy compatible API/worker; deploy frontend; smoke-test booking, tracking, manual review and no direct Data API access; monitor errors, capacity conflicts, overdue holds, mail lag and upload cleanup. Define a rollback owner before production changes.

## Health, TLS and observability

`/health/live` checks process/event-loop responsiveness, not external dependencies. `/health/ready` checks bounded database connectivity and compatible schema; it returns 503 when unsafe to serve. Auth JWKS, mail and Storage outages are separately monitored with defined degraded behavior rather than causing restart storms. Health responses must reveal no credentials or infrastructure internals.

Terminate HTTPS at a trusted proxy; forward headers only from configured trusted proxies. Use secure TLS to the origin where applicable, verified database/provider TLS, restrictive security headers/CSP, request size/time limits and HSTS after hostname/TLS validation. Monitor API latency/error rate, lock wait/deadlock counts, database saturation, outbox retries, proof review backlog, expired-hold reconciliation lag, storage growth and abnormal access. Redact structured logs and give operators actionable alerts.

## Backup, recovery and rollback

Proposed recovery targets: RPO <=24 hours, RTO <=4 hours, subject to approved provider plan and a timed drill. Determine available backups/PITR and retention from the selected Supabase plan; never assume availability. Database backups do not replace separately verified Storage-object backup/export coverage. Inventory private proof objects, Auth configuration, migration versions and required keys; keep restoration keys separate from encrypted backups. Restrict backup access and encrypt exports.

Before launch and periodically thereafter: restore an authorized backup into an isolated environment; restore corresponding object coverage; verify tenant/FK/counter/payment consistency and representative booking tracking; reapply deletion tombstones; record actual RPO/RTO and gaps. Never run restore drills against production.

Rollback: stop a bad rollout and pause new writes if invariants are at risk; retain maintenance access to resolve existing bookings. Redeploy the previous compatible immutable application artifact, with expand/contract schema compatibility verified. Prefer an additive forward fix for schema/data issues. Destructive down migrations and production restore require an explicit approved recovery plan, data-loss assessment, backup validation and write reconciliation. Restoring old data can lose reservations/payment reviews and requires business reconciliation; never silently reopen sold capacity.

## Outstanding operational decisions

Approve hosting and region, Supabase plan/pooling/TLS details, email sender/provider, upload scanning/PDF policy, secret manager/encryption rotation, on-call owner, backup/object retention and restoration tooling. Approve complete privacy/financial retention and public cancellation/refund terms before launch. These are real gates; no configured infrastructure is claimed.
