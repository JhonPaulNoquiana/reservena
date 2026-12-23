# Incremental implementation roadmap

Exactly 20 scoped milestones are retained. Commit 01 established documentation; Commit 02 implemented the application foundation. Commit 03 adds locally tested secure PostgreSQL connectivity and readiness; hosted verification remains blocked. Commit 04 implements the database baseline locally. Commit 05 adds locally tested Auth, identity and RBAC; hosted verification remains pending. Subsequent milestones require separate authorization.

| Commit | Scope | Depends on | Acceptance criteria |
| --- | --- | --- | --- |
| 01 | Product documentation and architecture | None | Required documents/configuration exist; links/diagrams/consistency checked, secrets excluded, no scaffold/migrations installed. |
| 02 | Application foundation implemented locally (remote CI unverified) | 01 | Verify compatible stable tool versions; initialize React/Vite strict TS and Go modules, local scripts and basic CI; lint/type checks/tests/build pass on clean checkout. No feature claims. |
| 03 | Secure PostgreSQL connectivity (local; hosted pending) | 02 | pgxpool, verified TLS, dbcheck, independent readiness, isolated TLS/outage/recovery/race tests and CI configuration. Hosted acceptance needs rotated credentials, official CA, authorization and actual SELECT 1. No schema/migrations. |
| 04 | Database baseline and isolation (local; hosted pending) | 03 | Reviewed Goose baseline, sqlc pipeline, roles/RLS/composite tenant keys and integrity guards tested against disposable PostgreSQL; migration impact/rollback documented. External application requires separate authorization. |
| 05 | Identity, memberships and RBAC (local; hosted pending) | 04 | JWT claims/rotation, idempotent profiles, active membership and platform grants, deny-default permissions and pooled RLS pass local tests. Membership mutations and last-owner protection remain part of the later staff workflow. |
| 06 | Business onboarding and activation | 05 | Draft/review/activation/suspension and slug rules implemented with audited authorization; no inactive business can accept bookings. |
| 07 | Catalog and deposit policy | 06 | Offerings, integer-centavo pricing, deposit snapshots and direct GCash/Maya instructions validate; historic values survive edits. |
| 08 | Availability and capacity primitives | 07 | Daily and fixed-slot pools/rules/exceptions, shared pools and multi-bucket allocation functions reject invalid values/overlap; concurrent capacity tests pass. |
| 09 | Reservation engine and idempotency | 08 | Atomic creation, stable intent/key uniqueness, status guards, release-once semantics and rollback pass 100-request oversell/race tests. |
| 10 | Holds, expiry and durable work | 09 | Deadline reconciliation and crash-safe worker/outbox with bounded retries work after downtime; equality/lock-wait expiry cases covered. |
| 11 | Guest/customer tracking access | 10 | Scoped hashed expiring/revocable tokens, encrypted replay/delivery, verified recovery/account linkage and safe own-booking API pass enumeration/isolation tests. |
| 12 | Private payment proofs and manual review | 11 | Validated private uploads/access, actual receipt review, financial state/refund records and atomic confirmation pass proof/expiry/replay races; upload never auto-verifies. |
| 13 | Frontend design system and shared shell | 03, 06, 11, 12 | Focused audience research, product DESIGN.md and approved visual concept; accessible responsive shell, routing, API/auth integration and loading/error/empty states verified in browser. |
| 14 | Public booking, tracking and sharing UI | 13, 07Ã¢â‚¬â€œ12 | Guest/account booking, capacity conflicts, proof submission, tracking/cancellation, canonical URL and QR work end to end on required widths and keyboard. |
| 15 | Business operations and customer dashboard | 14 | Tenant-scoped onboarding/catalog/availability/staff/reservation/review/customer UI and analytics work end to end; unauthorized controls/routes denied server-side. |
| 16 | Email and operational audit experience | 15, 10 | Booking/transition emails delivered by retried outbox; safe guest-link delivery, tenant audit views, backlog visibility and provider-failure journeys verified. |
| 17 | Manual subscriptions and admin tools | 16, 06 | Manual trial/renewal/grace/suspension, entitlement and verification queue UI work; expiry blocks new bookings while preserving servicing of existing ones. |
| 18 | Basic public discovery | 17 | Opt-in active-business category/search directory with paginated sanitized profiles works; inactive/non-entitled booking gates remain enforced. |
| 19 | Launch hardening and release rehearsal | 18 | Critical journeys, role/tenant/file/rate-limit/security tests, performance budgets, responsive/accessibility checks and build pass; approved retention/deletion/privacy policies and successful isolated backup/object restore drill recorded. |
| 20 | MVP release readiness and authorized pilot | 19 | Runbooks, support/incident ownership, release/rollback plan and documented acceptance evidence approved. Deploy only after separate explicit authorization; perform controlled Cebu pilot smoke checks and record remaining defects. |

## Dependency and scope notes

The table is ordered for a solo developer. Design-shell work could be developed independently after its dependencies stabilize, but do not start it as part of Commit 01. The schema baseline in 04 anticipates the documented entities; each domain milestone may add reviewed migrations and update OpenAPI. Early subscription/activation data gates exist before bookings; full administrative subscription workflows arrive in 17.

MVP readiness includes basic opt-in discovery and manually managed subscriptions, not automatic subscription charging. Commit 20 cannot claim production launch if authorization, privacy decisions, backup recovery or required acceptance evidence is missing. Keep such gates explicitly unresolved.

## After MVP validation (outside these 20 commits)

Explore richer local discovery/ranking and the future verticals (restaurants, private resorts, salons, event venues, photography studios, rentals) only after validating their capacity/resource needs. Native mobile apps, automated payment gateways/recurring billing, AI recommendations, SMS, loyalty, delivery, complex accounting and a distributed architecture are optional future investments, not launch blockers. Revisit finer-grained locking only after real per-business throughput measurements justify it.
