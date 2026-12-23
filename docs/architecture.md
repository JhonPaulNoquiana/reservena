# Architecture

## Implemented in Commit 02

The monorepo has a React/Vite SPA and Go/Chi HTTP service. React Router centralizes welcome/not-found routes with safe route errors and a root error boundary. TanStack Query owns development health checks; the centralized fetch client validates JSON with Zod, supports cancellation/timeouts and performs no automatic retries. React Hook Form and its Zod resolver are installed for future forms; no business forms are implemented. Strict TypeScript, Tailwind v4 tokens, an official shadcn Button foundation and self-hosted Manrope implement [DESIGN.md](../DESIGN.md).

Go uses explicit environment configuration, slog JSON logs, request IDs, security/body-limit/CORS/recovery middleware and signal-driven bounded graceful shutdown. The original `/api/v1/health` remains a fast no-store liveness response; readiness is added below. Commit 03 provides database connectivity. Storage, worker, notification and reservation integrations remain future work.

Development uses two non-root Docker services with loopback-only published ports, source bind mounts, dependency/build volumes, read-only root filesystems and dropped capabilities. Vite hot reload works through the frontend mount; `docker compose up --watch` enables backend source-triggered restart and compilation. CI has separate local-equivalent frontend/backend checks and no deployment. The target architecture below remains a plan, not current runtime behavior.

## Commit 03 connectivity implementation

Validated configuration constructs one pgxpool before the HTTP listener starts when enabled. TLS roots, hostname, allowed endpoint, pool bounds and timeouts are explicit; errors are redacted before crossing the infrastructure boundary. Liveness stays independent. Readiness calls the injected bounded Ping function; dbcheck performs SELECT 1 and actual client TLS verification. HTTP drains before the pool closes, including startup-listener failure cleanup. Disabled development is allowed and reports not ready; production/staging cannot disable the database.

The intended hosted route is the Dashboard Session Pooler on 5432, with explicit direct mode supported and no Transaction Pooler fallback. Hosted access is not verified or authorized in this task. A separate isolated Compose network tests the real driver against TLS PostgreSQL, with generated credentials and certificate-negative cases. See the [connection contract](database-connectivity.md).

## Commit 04 schema implementation

The private reservena schema uses Goose migrations, tenant-qualified foreign keys, transaction-scoped runtime RLS and sqlc pgx bindings. A public view projects only active verified businesses. The isolated migration runner uses a separate owner identity and verified TLS. The API continues checking connectivity during readiness and does not run migrations. See the [schema](database.md) and [role model](database-migrations.md).

## Commit 05 identity implementation

The browser handles email confirmation, login, recovery and session management through the Supabase client. Go verifies the JWT, binds its subject in a short PostgreSQL transaction and reads active identity, memberships and platform grants. Only idempotent profile synchronization opens a write transaction. A scoped membership endpoint establishes a second transaction-local selector after authorization. See [authentication](authentication.md).

## Decisions and system context

Use a single monorepo and a modular monolith: one React SPA and one Go application backed by Supabase PostgreSQL, Auth and Storage. Go is authoritative for business rules, authorization, pricing, capacity, reservation operations, payment verification and administration. Avoid Redis, brokers, microservices and Kubernetes until demonstrated operational needs justify them.

```mermaid
flowchart LR
  Customer[Customer or guest] --> SPA[React Vite frontend]
  Business[Owner or staff] --> SPA
  Admin[Super Admin] --> SPA
  SPA -->|Sign in and refresh only| Auth[Supabase Auth]
  SPA -->|HTTPS REST and bearer credentials| API[Go Chi API]
  API -->|Verify issuer signature and claims| Auth
  API -->|Tenant scoped transactions| DB[(Supabase PostgreSQL)]
  API -->|Private proof objects| Storage[Supabase Storage]
  Worker[Go worker in same codebase] --> DB
  Worker --> Mail[Email provider]
  Customer -->|Direct payment outside platform| Wallet[Business GCash or Maya account]
```

JWT verification ordinarily uses cached JWKS, not a live Auth request for every API call. Browser access to Supabase is for Auth and explicitly public configuration only; protected business data and private proofs go through Go. MVP proof uploads are streamed through Go after authorization and validation, avoiding a broad direct-upload policy.

## Module boundaries and relationships

| Module | Owns | Depends on |
| --- | --- | --- |
| Identity/access | User references, memberships, platform grants, request principal | Auth verifier and database |
| Businesses | Onboarding, verification, profiles, slugs | Identity/access |
| Catalog | Offerings, prices, deposit policies | Businesses |
| Availability | Schedules, exceptions, capacity pools/buckets | Businesses, catalog |
| Reservations | Holds, allocations, lifecycle, guest tracking, idempotency | Catalog, availability, identity/access |
| Payments | Proof metadata and manual decisions, refund records | Reservations through an explicit transaction service |
| Customers | Tenant customer records and verified account linkage | Identity/access, reservations |
| Subscriptions | Manual plans, entitlements, grace and suspension | Businesses, platform grants |
| Discovery | Sanitized public projections, booking links and QR | Active business/catalog reads |
| Notifications | Durable outbox, email rendering and retry | Committed domain events |
| Audit/reporting | Append-only audit events and tenant-scoped aggregates | Domain transaction writes and read queries |

Keep handlers thin: parse/validate, authorize, call domain service, map response. Domain services coordinate repositories and explicit transactions; sqlc queries and pgx implement persistence. Cross-module writes use a small coordinating service and the same database transaction rather than HTTP calls between modules. Do not create generic repository frameworks or one interface per struct by default.

Proposed backend layout is described in [backend/README.md](../backend/README.md). Shared platform code is limited to configuration, database connections, authentication middleware, logging, mail and storage adapters. The worker can initially run in the API process with graceful shutdown and PostgreSQL work claiming; it remains the same codebase if later run as a separate process.

## Authentication, authorization and tenant isolation

1. Browser signs in with Supabase Auth and sends its user access JWT to Go. Public routes accept no authority from optional unverified claims.
2. Go verifies the asymmetric signature with trusted project JWKS, algorithm allowlist, issuer, audience, expiry/not-before and subject. Unknown keys trigger a bounded refresh; invalid or unverifiable tokens fail closed.
3. Go resolves active user and business membership for the target resource on each privileged request. Request business ID is a selector, never proof of access. Platform-admin grants are separate database records.
4. Go opens a transaction and sets transaction-local tenant/actor context for RLS defense in depth. Queries also include business predicates and composite foreign keys.
5. Explicit platform operations use a separately constrained path/role with audited grants. Guest operations use a single-reservation hashed tracking capability; no tenant enumeration is allowed.

The runtime role is not the table owner and cannot bypass RLS or perform DDL. Protected tables live in an unexposed application schema with no browser roles granted access; force RLS where applicable. Do not expose security-definer functions that bypass this boundary. See [security](security.md).

## Reservation and notification flow

```mermaid
sequenceDiagram
  participant C as Customer
  participant A as Go API
  participant D as PostgreSQL
  participant W as Worker
  C->>A: Submit booking and idempotency key
  A->>A: Validate contact and requested offering
  A->>D: Begin and claim scoped key
  A->>D: Lock eligibility and ordered capacity buckets
  A->>D: Reconcile expired holds and validate capacity
  A->>D: Write reservation allocation audit and outbox
  A->>D: Commit
  A-->>C: Booking result and guest capability if applicable
  W->>D: Claim due outbox records
  W-->>C: Confirmation email
  C->>A: Submit proof before hold deadline
  A->>D: Validate proof and transition atomically
  Note over A,D: Payment remains unverified until staff decision
```

No upload, mail call, or provider network operation runs while holding inventory locks. Upload validation happens first in private quarantine; transactionally attach the accepted metadata only if the reservation remains eligible. Delete orphan objects asynchronously. Proof verification and reservation confirmation commit together and must fail if capacity was released. [Business rules](business-rules.md) define deadlines; [database](database.md) defines lock order and transaction guarantees.

## Failure boundaries

Database failure rolls back the entire mutation. Email/storage failure never rewrites a committed reservation. Outbox delivery is at least once with stable event IDs and provider idempotency where available. After a crash following provider acceptance but before acknowledgement, a duplicate email remains possible; templates must be safe to repeat. Health endpoints distinguish process liveness from database readiness. Multi-instance deployment requires database-coordinated jobs and shared rate limits before scaling beyond one instance.
