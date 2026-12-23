# PostgreSQL schema and invariants

Commit 04 establishes the private `reservena` schema on disposable PostgreSQL. Goose owns schema changes and sqlc generates parameterized pgx/v5 queries from the migration SQL. The API retains its [read-only connectivity contract](database-connectivity.md). See [migration and role operations](database-migrations.md) for local execution and hosted prerequisites.

## Entities and ownership

| Entity | Important fields and relationships |
| --- | --- |
| `users` | PK `id` (future verified Auth subject), `display_name`, `status` |
| `platform_grants` | PK `(user_id, capability)`, user FK, `revoked_at` |
| `businesses` | PK `id`, globally unique `slug`, name, description, contact email/phone, timezone, currency, status, verification status, branding JSON object |
| `business_memberships` | PK `(business_id, user_id)`, business and user FKs, role, status, staff payment-review flag |
| `capacity_pools` | Tenant key, name, daily/slot mode |
| `offerings` | Tenant key and pool FK, product/service kind, name, description, price/currency, deposit type and centavos or basis points, active/reservable flags, quantity limits, capacity per unit and lead minutes |
| `availability_rules` | PK `(business_id, pool_id, weekday, opens_at)`, pool FK, `closes_at`, capacity |
| `availability_exceptions` | PK `(business_id, pool_id, service_date)`, pool FK, closed flag or capacity override |
| `capacity_buckets` | Tenant key and pool/mode FK, service date, start/end instants, capacity and allocated units |
| `customers` | Tenant key, optional user FK, name, email, phone |
| `reservations` | Tenant key, customer/offering/primary bucket FKs, pool, scoped booking intent, public reference, date/timezone/start/end, quantity, unit/total/deposit centavos, currency, status, hold expiry and cancellation policy JSON object |
| `reservation_allocations` | PK `(business_id, reservation_id, bucket_id)`, same-pool reservation/bucket FKs, units, creation and release timestamps |
| `guest_tracking_tokens` | Tenant key, reservation FK, unique 32-byte `token_hash`, expiry and revocation |
| `payments` | Tenant key, one per reservation, reviewer membership FK, method, status, amount/refund centavos, currency, method reference, submission/review timestamps, rejection reason |
| `payment_proofs` | Tenant key, payment FK, unique private object key, content type, size, SHA-256 digest and submission time |
| `subscription_plans` | PK `id`, unique code, name, price/currency, interval months, active flag |
| `business_subscriptions` | Tenant key, plan FK, status, period start/end, trial and grace end, price/currency snapshot |
| `audit_events` | PK `id`, optional business and actor FKs, action, resource type/ID, correlation ID, outcome, reason code, occurrence time |
| `idempotency_records` | PK `(business_id, principal_hash, operation, key_hash)`, tenant/reservation FKs, request hash and expiry |

Tenant key means PK `(business_id, id)`. Mutable profiles, businesses, memberships, catalog, buckets, customers, reservations, payments and subscription tables use `created_at` and trigger-maintained `updated_at`. The security-barrier view `public_businesses` exposes ID, slug, name, description, timezone and currency for active, verified businesses.

```mermaid
erDiagram
  USERS ||--o{ PLATFORM_GRANTS : receives
  USERS ||--o{ BUSINESS_MEMBERSHIPS : holds
  BUSINESSES ||--o{ BUSINESS_MEMBERSHIPS : has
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
  CAPACITY_BUCKETS ||--o{ RESERVATIONS : primary_bucket
  RESERVATIONS ||--o{ RESERVATION_ALLOCATIONS : consumes
  CAPACITY_BUCKETS ||--o{ RESERVATION_ALLOCATIONS : tracks
  RESERVATIONS ||--o| PAYMENTS : has
  BUSINESS_MEMBERSHIPS o|--o{ PAYMENTS : reviews
  PAYMENTS ||--o{ PAYMENT_PROOFS : supports
  RESERVATIONS ||--o{ GUEST_TRACKING_TOKENS : grants
  SUBSCRIPTION_PLANS ||--o{ BUSINESS_SUBSCRIPTIONS : defines
  BUSINESSES ||--o{ BUSINESS_SUBSCRIPTIONS : holds
  BUSINESSES ||--o{ IDEMPOTENCY_RECORDS : scopes
  RESERVATIONS o|--o{ IDEMPOTENCY_RECORDS : result
  BUSINESSES o|--o{ AUDIT_EVENTS : audits
  USERS o|--o{ AUDIT_EVENTS : acts
```

Commit 05 provisions profiles using verified Supabase subject UUIDs. Migration 00008 restricts runtime profile inserts to the bound subject and fixed initial name. It also adds a subject-filtered membership view and requires active membership alongside the tenant selector for protected table reads. The Auth FK remains deferred so the baseline runs on ordinary PostgreSQL and provider deletion behavior can be reviewed first. The application schema has no dependencies on Supabase-managed `auth` or `storage`.

## Constraints and indexes

- Every tenant-owned row has non-null `business_id`. Give referenced rows a unique `(business_id, id)` key and use composite foreign keys for memberships, offerings/pools, reservations/customers, payments/reservations, proofs/payments, and allocations/reservations/buckets. A valid ID from another tenant must fail at the database boundary.
- Memberships allow owner/staff with invited, active or revoked status. Platform grants are separate. The business workflow must transfer ownership and protect the last active owner under the business lock.
- Money uses checked `bigint` centavos and `PHP`. Catalog and plan prices are bounded at 100,000,000,000 centavos, quantities at 10,000, and payments at 1,000,000,000,000,000 centavos. A reservation stores its original unit price, total and deposit independently of the catalog. Subscription periods snapshot price. Go will compute percentage deposits from integer basis points with rounding up as specified in [business rules](business-rules.md). Use an overflow-safe quotient and remainder before rounding.
- Weekly rules use local ISO weekdays and wall times. Service dates are local calendar dates. Bounds and deadlines are `timestamptz`. Go must validate IANA zones, resolve local calendar boundaries, and materialize only a bounded booking horizon. Daily buckets are unique by pool/date, and every bucket start is unique per pool. Reject partially overlapping slot intervals in the future schedule transaction under the business lock.
- Guests can have no user FK. Normalize email with trim/lowercase and phone to E.164. The scoped lookup indexes permit contacts shared by unrelated customers or tenants. Retention and anonymization must preserve financial/audit history.
- Payment status and reservation status use independent checked values. Reviewer membership is tenant-safe. Approval still requires an active authorized reviewer and separate business logic. Store only private proof metadata and issue short-lived signed URLs after future object access checks.
- Restrictive foreign keys block hard deletion of histories with dependents. Plan lifecycle changes, retention, anonymization and deletion under explicit transactions. Audit is append-oriented and mutable by its owner. Future writes must append scoped identifiers and reason codes atomically with privileged changes. No free-form audit payload is stored.
- Idempotency stores three 32-byte digests and an optional tenant-qualified reservation result, without a stored response body. The future mutation claims the key before taking domain locks, compares the fingerprint on replay and deletes expired keys in bounded batches after the retry window.
- Unique keys support slug, membership, allocation and intent lookups. Supporting indexes cover tenant catalog, FK traversal, pool/date slots, status/date reservations, pending deadlines and payments, scoped contacts, subscription periods, audit history and idempotency expiry.

## Capacity guarantee and future transaction protocol

PostgreSQL checks `0 <= allocated_units <= capacity`. The generated `TryAllocateCapacity` update checks a positive requested amount against the remaining capacity on the same row it writes. PostgreSQL serializes conflicting updates and rechecks the predicate. A transaction rollback undoes the update. Commit 04 exercises this with distinct verified TLS connections under the migration identity. Runtime cannot update the counter.

The reservation engine must keep counters and unreleased allocation rows consistent across creation, expiration, release and review. That cross-table invariant, state transitions, exactly-once release and stale operation handling require future transactional enforcement. The initial protocol serializes inventory-affecting writes on the business row. Benchmark NFR-004 before adopting finer locks.

1. Begin a short transaction. Claim the scoped idempotency record with unique insertion; a simultaneous duplicate waits for that transaction then replays its result or returns a retryable in-progress response. A different request hash conflicts. Claim before domain locks on every request using this path.
2. Lock the business row `FOR UPDATE`. Activation, subscription, membership, schedule, catalog, booking, proof-review, cancellation and expiry mutations for that business follow the same lock. Validate current actor, active membership and operation-specific entitlement after acquiring it. Guests have only scoped booking/tracking capabilities. Platform operations affecting multiple businesses lock business IDs in sorted order.
3. Materialize needed buckets using unique-conflict-safe insertion; lock affected buckets in ascending stable ID order. Lock reservations/payments in stable order after the business lock. Because every tenant inventory mutation holds the same business lock, reconciliation cannot race another tenant-local allocation or acquire locks in an opposing order.
4. Reconcile overdue pending reservations whose allocations affect these buckets. Compare to current database time after locking; mark expired and release each allocation once, with event/audit/outbox records. Workers use the same protocol in small batches per tenant; they never lock a reservation first and then its business.
5. Recompute offering price, deposit, deadline, lead time, closure, quantities and every required bucket from database state. Validate counters; guarded updates to **all** buckets must succeed, or roll back everything. No external calls occur in this transaction.
6. Insert reservation, payment, allocations, hashed guest capability and audit, then finalize the idempotent result reference. Add state history and outbox writes when those schemas are implemented. Commit once. Mutations check expected state/version to reject stale requests. Financial verification and confirmation share this transaction.
7. Send response after commit. Rollback on any failure. Bounded retries for serialization/deadlock failures rerun the whole transaction with the same key, never individual capacity statements. Timeouts return a retryable error without claiming the booking failed if commit outcome is unknown.

Availability preflight is advisory. Model expiry with stored status and deadline and compare against the current database clock after waiting for locks. State event sequencing, transition functions or equivalent narrow write capabilities, cross-row reconciliation and notification outbox are future implementation work.

## Migration, rollback and tests

Goose will own numbered reviewed migrations; sqlc owns generated query bindings. Separate migration owner from runtime roles. Use forward-compatible expand/backfill/validate/contract changes, bounded lock timeouts, backup before risky changes and staged rollout against synthetic data. Add constraints after data validation; assess long index builds and transaction limitations before scheduling them.

Each migration documents impact, rollback feasibility, data-loss risk and application compatibility. Prefer forward fixes for destructive or data-transforming changes; never blindly run down migrations in production. Local rollback tests use disposable databases only. Production recovery needs explicit authorization and the [deployment runbook](deployment.md).

Commit 04 tests constraints, composite FKs, real runtime RLS and privilege denial, generated queries, competing allocation, rollback and migration reapplication in the isolated fixture. Future tests cover hosted/Data API grants, multi-bucket booking, exact-once release, proof/expiry races, revocation races, worker restart and backup restoration.
