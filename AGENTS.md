# ReserveNa engineering instructions

## Scope and source of truth

ReserveNa is a commercial multi-tenant reservation SaaS for Cebu City food businesses. Read [requirements](docs/requirements.md), [architecture](docs/architecture.md), and the affected domain documents first. All product capabilities remain planned at Commit 01. Follow the currently authorized milestone only; the [roadmap](docs/roadmap.md) does not authorize executing subsequent commits.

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

Use the smallest relevant checks that establish correctness. Backend changes require meaningful unit/integration coverage, including tenant boundaries, concurrency, rollback and idempotency. Frontend changes require lint/types/tests/build and actual browser checks of the changed flows, responsive widths (375, 390, 768, 1024, 1280, 1440, 1920), keyboard behavior, console and request failures. Document skipped/unavailable checks honestly; do not claim a full WCAG audit from focused checks.

For documentation, check links, consistent terminology, Mermaid syntax, secret exclusions and `git diff --check`. Inspect status and the candidate changes before reporting completion. Keep scoped Conventional Commits; do not automatically commit, push, rewrite history, delete branches, or move to the next milestone. Never claim implemented behavior based solely on a plan.
