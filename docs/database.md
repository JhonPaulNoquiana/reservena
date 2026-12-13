# Database connectivity and proposed design

## Implemented connectivity (Commit 03)

[database-connectivity.md](database-connectivity.md) defines pgxpool, Session Pooler selection, TLS/hostname validation, configuration, diagnostics, lifecycle and isolated integration testing. Local TLS verification is distinct from hosted Supabase verification, which remains blocked. No application schema, roles, grants, migrations or business SQL are implemented. The entity/constraint/concurrency plan below remains future work for separately authorized milestones.

Use Supabase PostgreSQL with Goose migrations and sqlc parameterized queries. This document defines intended invariants; it is not evidence that constraints, RLS or roles currently exist.

## Entities and ownership

| Entity | Important fields and relationships |
| --- | --- |
| users | Auth subject UUID reference, account state; no copied password data |
| platform_grants | User, capability, status; separate from business roles |
| businesses | Owner-independent business identity, unique slug, timezone, activation state, branding |
| business_memberships | Business, user, owner/staff role, explicit permissions, active status |
| offerings | Business, pool, product/service type, price/deposit and scheduling policy |
| capacity_pools | Business, unit definition, daily/slot mode |
| availability_rules / availability_exceptions | Business/pool, local schedule, closure and capacity overrides |
| capacity_buckets | Business/pool, local service date or UTC slot bounds, capacity and allocated units |
| customers | Business-scoped contact profile, optional verified user link |
| reservations | Business/customer/offering, optional account subject, unique booking intent, status, quantity, total/deposit centavos, policy snapshots, deadlines, service date/instants, version |
| reservation_allocations | Business/reservation/bucket, positive units, release marker |
| reservation_events | Business/reservation, previous/next state, actor, reason, time, event sequence |
| payments | Business/reservation, separate payment state, required/verified/refund amounts and external reference |
| payment_proofs | Business/payment, private object key, checksum, MIME/size, submission/review metadata; immutable attempts |
| guest_tracking_tokens | Business/reservation, unique token hash, expiry, revocation; never plaintext |
| subscription_plans / business_subscriptions | Platform plan definitions and business entitlement periods/manual renewal events |
| idempotency_records | Business, principal scope, route, key hash, request hash, status, encrypted safe replay response, expiry |
| audit_events | Business when applicable, immutable actor/action/result/correlation metadata; platform events may have no business |
| notification_outbox | Business/reservation/event, recipient reference, encrypted sensitive payload if needed, attempt/lease/retry metadata |

```mermaid
erDiagram
  USERS ||--o{ PLATFORM_GRANTS : receives
  USERS ||--o{ BUSINESS_MEMBERSHIPS : holds
  BUSINESSES ||--|{ BUSINESS_MEMBERSHIPS : has
  BUSINESSES ||--o{ OFFERINGS : owns
  BUSINESSES ||--o{ CAPACITY_POOLS : owns
  CAPACITY_POOLS ||--o{ OFFERINGS : supplies
  CAPACITY_POOLS ||--o{ AVAILABILITY_RULES : schedules
  CAPACITY_POOLS ||--o{ AVAILABILITY_EXCEPTIONS : overrides
  CAPACITY_POOLS ||--o{ CAPACITY_BUCKETS : contains
  BUSINESSES ||--o{ CUSTOMERS : owns
  USERS o|--o{ CUSTOMERS : verified_link
  CUSTOMERS ||--o{ RESERVATIONS : requests
  OFFERINGS ||--o{ RESERVATIONS : booked_as
  RESERVATIONS ||--|{ RESERVATION_ALLOCATIONS : consumes
  CAPACITY_BUCKETS ||--o{ RESERVATION_ALLOCATIONS : tracks
  RESERVATIONS ||--|{ RESERVATION_EVENTS : records
  RESERVATIONS ||--|| PAYMENTS : has
  PAYMENTS ||--o{ PAYMENT_PROOFS : supports
  RESERVATIONS ||--o{ GUEST_TRACKING_TOKENS : grants
  SUBSCRIPTION_PLANS ||--o{ BUSINESS_SUBSCRIPTIONS : defines
  BUSINESSES ||--o{ BUSINESS_SUBSCRIPTIONS : holds
  BUSINESSES ||--o{ IDEMPOTENCY_RECORDS : scopes
  BUSINESSES ||--o{ AUDIT_EVENTS : audits
  RESERVATIONS ||--o{ NOTIFICATION_OUTBOX : emits
```

Diagram relationships are conceptual; the constraints below govern actual tenant consistency. Platform configuration is not tenant-owned, and users may belong to many businesses. Do not cascade Auth-user deletion through financial history; anonymize/link-null under approved retention rules. Cross-schema Auth FK lifecycle must be validated against Supabase deletion behavior before migration.

## Constraints and indexes

- Every tenant-owned row has non-null `business_id`. Give referenced rows a unique `(business_id, id)` key and use composite foreign keys for memberships, offerings/pools, reservations/customers, payments/reservations, proofs/payments, and allocations/reservations/buckets. A valid ID from another tenant must fail at the database boundary.
- Membership uniqueness `(business_id, user_id)`; normalize slug and enforce globally unique slug plus shape/reserved-name checks. Serialize owner-membership edits with the business lock so the last-owner guard cannot race.
- Money: `bigint` centavos, currency `PHP`, checked business-safe maxima, `total >= 0`, `0 <= deposit <= total`, refund due/refunded bounded by recorded verified receipts. Units/quantities are positive bounded integers; bucket `0 <= allocated_units <= capacity`. Check duration/start-end ordering, statuses and valid timezone inputs. No floating-point money or cross-row CHECK subqueries.
- Dates describe local schedules; instants use `timestamptz` with UTC connections. Persist IANA timezone/policy snapshots. Prefer `NOT NULL` for invariants; nullable values require explicit semantics.
- Unique buckets `(business_id, pool_id, service_date)` for daily mode or `(business_id, pool_id, starts_at, ends_at)` for slot mode using appropriate partial uniqueness. Fixed slot definitions cannot overlap; enforce with a range exclusion constraint per pool if intervals are stored. Choose/validate any required extension at migration design time.
- Unique allocation `(business_id, reservation_id, bucket_id)`; unique booking intent `(business_id, booking_intent_id)`. Idempotency uniqueness `(business_id, principal_scope, route, key_hash)`. No uniqueness by contact/date alone, which would block legitimate repeat orders.
- Unique normalized external payment reference `(business_id, method, reference)` when present; review needs an attributable reviewer and timestamp. Proof attempts remain immutable, with one current review target per payment.
- Reservation status changes use a database transition function and guard trigger with the [canonical transition table](business-rules.md). Revoke unrestricted status/allocation/counter DML from runtime roles. The function validates previous status, deadline, actor capability, payment condition and version; writes events and capacity effects atomically. Database checks/triggers enforce valid initial states as well as updates.
- A narrowly granted database booking function owns allocation/counter writes, locks buckets, and performs guarded counter updates (`allocated_units + requested <= capacity`). Release only changes an unreleased allocation and decrements its exact units once. Reject mutations outside approved functions; deferred consistency triggers verify counters against unreleased allocations at commit. A transition rollback also rolls back counters, audit and outbox. Restrict function owner/search path and revoke PUBLIC execute; do not use a broad privileged RPC exposed to browser roles.
- Index referencing FK columns, including composite tenant FKs. Query indexes start with tenant where appropriate: reservations `(business_id, status, service_date, id)`, deadline partial indexes for pending states, customers `(business_id, normalized_contact)`, audit `(business_id, created_at, id)`, outbox `(next_attempt_at, id)` for pending work. Validate plans against measured workloads; avoid speculative indexes.

## Transactional concurrency protocol

For a practical initial MVP, **all inventory-affecting writes for one business serialize on that business row**. This deliberately trades per-business write throughput for a clear correctness boundary. Different businesses remain independent. Benchmark NFR-004; only adopt finer-grained concurrency after measurements and a new lock design.

1. Begin a short transaction. Claim the scoped idempotency record with unique insertion; a simultaneous duplicate waits for that transaction then replays its result or returns a retryable in-progress response. A different request hash conflicts. Claim before domain locks on every request using this path.
2. Lock the business row `FOR UPDATE`. Activation, subscription, membership, schedule, catalog, booking, proof-review, cancellation and expiry mutations for that business follow the same lock. Validate current actor, active membership and operation-specific entitlement after acquiring it. Guests have only scoped booking/tracking capabilities. Platform operations affecting multiple businesses lock business IDs in sorted order.
3. Materialize needed buckets using unique-conflict-safe insertion; lock affected buckets in ascending stable ID order. Lock reservations/payments in stable order after the business lock. Because every tenant inventory mutation holds the same business lock, reconciliation cannot race another tenant-local allocation or acquire locks in an opposing order.
4. Reconcile overdue pending reservations whose allocations affect these buckets. Compare to current database time after locking; mark expired and release each allocation once, with event/audit/outbox records. Workers use the same protocol in small batches per tenant; they never lock a reservation first and then its business.
5. Recompute offering price, deposit, deadline, lead time, closure, quantities and every required bucket from database state. Validate counters; guarded updates to **all** buckets must succeed, or roll back everything. No external calls occur in this transaction.
6. Insert reservation, payment, allocations, state event, hashed guest capability, audit and outbox; finalize encrypted idempotent replay data. Commit once. For mutations, use expected reservation version/state to reject stale requests. Financial verification and confirmation share this transaction.
7. Send response after commit. Rollback on any failure. Bounded retries for serialization/deadlock failures rerun the whole transaction with the same key, never individual capacity statements. Timeouts return a retryable error without claiming the booking failed if commit outcome is unknown.

The database functions, constraints, privilege restrictions and lock protocol form the overbooking defense. An application availability preflight is advisory only. RLS alone does not prevent overselling. Never use `now()` in a partial-index predicate to model expiry; use stored status/deadline and transactional reconciliation. Compare deadlines using current statement/database clock after waiting for locks, not a transaction-start timestamp that can become stale.

## Migration, rollback and tests

Goose will own numbered reviewed migrations; sqlc owns generated query bindings. Separate migration owner from runtime roles. Use forward-compatible expand/backfill/validate/contract changes, bounded lock timeouts, backup before risky changes and staged rollout against synthetic data. Add constraints after data validation; assess long index builds and transaction limitations before scheduling them.

Each migration documents impact, rollback feasibility, data-loss risk and application compatibility. Prefer forward fixes for destructive or data-transforming changes; never blindly run down migrations in production. Local rollback tests use disposable databases only. Production recovery needs explicit authorization and the [deployment runbook](deployment.md).

Required future integration tests: cross-tenant FKs/RLS and denied Data API writes; invalid status/amount/capacity rejection through direct runtime SQL; simultaneous creation at capacity; multi-bucket all-or-nothing allocation; duplicate keys/intents; cancelled/expired release exactly once; proof/expiry races at equality; staff revocation/suspension races; counter reconciliation; worker restart; migration up/rollback compatibility and backup restoration. Commit 03 uses only SELECT-based local connectivity tests and ephemeral test files; no application database schema or hosted data is touched.
