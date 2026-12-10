# Product requirements (planned)

ReserveNa — Book local. Book easy. / Ayaw nag hulat, ReserveNa! Initial market: Cebu City, Philippines; PHP; Asia/Manila. The MVP serves lechon, catering, and food reservation businesses. Restaurants, private resorts, salons, event venues, photography studios and rental businesses are future verticals, subject to domain validation.

## Roles and user stories

| Role | Story and authority |
| --- | --- |
| Super Admin | As an operator, I verify businesses and manage platform access and subscriptions through explicit, audited platform permissions. |
| Business Owner | As an owner, I configure my business, catalog, capacity, staff and policies, then review reservations and payments. |
| Business Staff | As staff, I operate reservations and review proofs only for active memberships that grant those capabilities. I cannot manage owners or subscriptions. |
| Customer | As a customer, I book and track my own reservations; an account is optional. Guest access uses a scoped secret, not a guessable reservation number. |

Business roles belong to memberships, never a global user role. One user can hold different roles in multiple businesses. A separate platform-admin grant is never inferred from business ownership. Linking guest history to an account requires verified possession and explicit consent; matching email alone is insufficient.

## Functional requirements and acceptance criteria

Every row is an MVP requirement unless marked future. IDs are stable references for later tests.

| ID | Requirement | Acceptance criterion |
| --- | --- | --- |
| FR-001 | Business registration/onboarding | Owner can create a draft business and complete required profile and payment instructions without public booking access. |
| FR-002 | Verification/activation | Only a Super Admin can activate a complete business after recorded review; suspension blocks new bookings while preserving existing obligations. |
| FR-003 | Profile, branding and slug | Owner can edit branding and receive a normalized unique public slug; duplicates and reserved slugs fail safely. |
| FR-004 | Products/services | Owners manage active offerings, integer-centavo prices, lead time, capacity pool assignment and deposit policy; historic bookings retain price/policy snapshots. |
| FR-005 | Availability/capacity | Date and time schedules, exceptions and capacity pools produce server-computed availability; concurrent requests cannot exceed capacity. |
| FR-006 | Guest/account reservations | Guest can book without registration using contact details; account users may access only their own bookings. |
| FR-007 | Temporary holds | Deposit-required bookings hold capacity until a server-generated deadline; expired holds release once even after worker downtime. |
| FR-008 | Deposits | Server snapshots the required deposit and business GCash/Maya instructions; no-deposit bookings confirm atomically when capacity is available. |
| FR-009 | Manual proof review | Customer uploads a private proof; authorized business reviewer records verified/rejected decision and reason. Upload alone never verifies payment. |
| FR-010 | Tracking/lifecycle | Customer can view safe status using account ownership or guest token; illegal transitions fail without changing inventory. |
| FR-011 | Customer management | Business can view/search only its own customers and reservation history; identity is never shared across tenants implicitly. |
| FR-012 | Dashboard/analytics | Business sees tenant-scoped counts, reservation totals and verified payment totals for a specified business-local date range; refunds are distinguished. |
| FR-013 | Share links/QR | Active business gets a canonical HTTPS booking URL and a QR encoding that public URL without customer secrets. |
| FR-014 | Public discovery | Opted-in active businesses appear in a basic paginated Cebu category/search listing; private contact/payment data stays hidden. Rich marketplace ranking is future. |
| FR-015 | Subscriptions | Super Admin records manual subscription activation, renewal and suspension; owners see entitlement and expiry. No automatic recurring billing is required. |
| FR-016 | Audit logging | Business/admin writes include actor, tenant, action, timestamp, outcome and correlation ID; proof decisions and status changes are traceable. |
| FR-017 | Email | Committed bookings and material transitions enqueue email; retries cannot undo a booking or send an unbounded duplicate stream. Guest tracking delivery avoids logging secrets. |
| FR-018 | Memberships and RBAC | Owner can manage scoped staff permissions without removing the last owner; removed staff lose access on the next request. |
| FR-019 | Idempotency | Same scoped key and payload replays one result; changed payload conflicts; simultaneous identical requests create only one reservation. |
| FR-020 | Cancellation/expiration | Eligible customer or staff cancellation and overdue expiration release capacity exactly once, preserve financial history and disclose manual refund obligations. |

## Non-functional requirements

| ID | Requirement and measurable acceptance target |
| --- | --- |
| NFR-001 | Isolation: forged business IDs, cross-tenant foreign keys and direct Data API attempts cannot read or mutate protected tenant data. |
| NFR-002 | Integrity: 100 simultaneous attempts for a pool of 10 units commit at most 10 units; failures leave no partial reservations, payments or allocations. |
| NFR-003 | Reliability: restart/retry/worker outage tests preserve idempotency and capacity; outbox notifications recover without rolling back committed work. |
| NFR-004 | Performance: proposed launch budget p95 API reads <500 ms and reservation transactions <1 s at 20 concurrent clients against a documented staging dataset, excluding external upload/email latency. Benchmark and approve infrastructure before launch. |
| NFR-005 | Accessibility: target WCAG 2.2 AA; verify keyboard/focus, labels, validation, contrast, reduced motion and responsive behavior at the widths in AGENTS.md. Focused checks do not certify full compliance. |
| NFR-006 | Operations: proposed availability objective 99.5% monthly; proposed recovery RPO <=24 h and RTO <=4 h require a successful restore drill and approved hosting plan. These are targets, not current guarantees. |
| NFR-007 | Maintainability: strict types, clear module ownership, parameterized SQL, contract documentation and CI checks gate changes once applications exist. |
| NFR-008 | Privacy/security: implement the controls and prelaunch gates in [security](security.md); logs, builds and repository contain no production secrets or unnecessary personal data. |

## MVP scope and exclusions

The MVP includes the functional rows above with a basic discovery directory and manually administered subscriptions. It supports direct-to-business manual payments only. ReserveNa does not custody, transfer, automatically settle, or promise refunds of funds.

Native Android/iOS apps, automated payment gateways, AI recommendations, automated SMS, loyalty points, delivery logistics, complex accounting, microservices and automatic recurring subscription billing are excluded from mandatory launch scope. Future verticals and richer marketplace discovery follow validation after MVP.

Launch acceptance requires the [business state machines](business-rules.md), isolation and concurrency tests, guest booking/payment review journeys, accessible responsive UI, notifications, subscription enforcement, backup restoration, privacy review and operational ownership. [Roadmap](roadmap.md) commits 02–20 are proposals and require separate authorization.
