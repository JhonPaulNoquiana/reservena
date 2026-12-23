# Business rules and canonical policy

All durations below are proposed MVP defaults, configurable within server-approved bounds and subject to launch policy review. Existing bookings retain immutable price, deposit, timezone and cancellation-policy snapshots.

Commit 04 implements database checks for permitted values, tenant-linked records and monetary snapshots. Ownership transfers, transitions, hold release, payment authorization and subscription entitlements require the future domain transactions described below. The [schema contract](database.md) identifies the guarantees that exist today. Commit 05 verifies active profiles, active tenant memberships and explicit platform grants. Membership changes, ownership transfer and last-owner protection remain future business operations.

## Business activation, catalog and availability

Business lifecycle: `draft -> pending_review -> active`; Super Admin may reject review back to `draft` with reasons or change `active -> suspended`. Only Super Admin reactivates a suspended business after review. Activation requires a verified owner, complete required profile, unique normalized slug, valid offerings/schedules, direct payment instructions where deposits apply, and an active manual subscription/trial entitlement. Slugs are lowercase ASCII alphanumeric words separated by hyphens, 3–63 characters; reserve platform paths such as `admin`, `api`, `auth`, `book`, `businesses`, and `support`. Keep slugs immutable after activation for MVP to avoid broken QR links.

Owner controls branding, offerings, capacity, schedules, staff and deposit/cancellation rules. Staff may manage reservations and manually review payments when granted permission; no owner-management or subscription rights. Never remove or demote the last active owner. Business suspension or subscription expiry blocks new holds and new proof submissions, but permits tracking, authorized review of existing proofs, cancellation, completion and refund recording. Those operations must not be disabled by a billing gate.

Availability uses business-local schedules and explicit closure/holiday overrides. Date-based food orders consume quantities from a daily pool; time-based appointments consume quantities from configured fixed slot buckets. An offering references a shared pool so products sharing production capacity cannot each oversell it. Multi-slot offerings consume every intersected half-open `[start, end)` bucket; arbitrary free-form overlaps and named-resource scheduling are future scope. Validate booking horizon, lead time, closure exceptions, min/max quantities and active offering on the server. One offering per reservation in MVP; bundles/carts are future.

Materialize unique buckets transactionally before locking them; lazy creation uses unique-conflict handling. Date-based service dates are local `date` values; actual deadlines and slot instants are UTC `timestamptz`. Store the IANA timezone and policy snapshot. Editing schedules, pool mappings, prices or timezone never silently moves an existing booking. Do not reduce a bucket below committed/held usage. A closure affecting bookings requires an explicit staff resolution process, not silent cancellation.

## Reservation lifecycle

Canonical status values: `pending_payment`, `pending_verification`, `confirmed`, `completed`, `cancelled`, `expired`, `rejected`. There is no persistent `draft` reservation. Creation enters `pending_payment` when a deposit is required, otherwise `confirmed`, in the same capacity transaction.

| From | To | Actor and guard | Capacity effect |
| --- | --- | --- | --- |
| Creation | pending_payment | Guest/customer; active business, entitlement, availability and required deposit | Allocate requested units |
| Creation | confirmed | Guest/customer; same checks, no deposit required | Allocate requested units |
| pending_payment | pending_verification | Customer; valid accepted proof before hold deadline | Retain allocation; set review deadline once |
| pending_payment | expired | Worker or transactional reconciliation; hold deadline reached | Release once |
| pending_payment | cancelled | Customer or authorized staff; snapshot policy permits customer cancellation | Release once |
| pending_verification | confirmed | Authorized reviewer; bank/wallet receipt checked, deposit covered, review deadline not reached | Retain allocation |
| pending_verification | rejected | Authorized reviewer; invalid/unverifiable payment, mandatory reason | Release once |
| pending_verification | expired | Worker or reconciliation; review deadline reached | Release once |
| pending_verification | cancelled | Customer under policy or authorized staff | Release once; preserve possible payment obligation |
| confirmed | completed | Authorized staff after scheduled service end | Retain historical allocation; bucket is no longer bookable |
| confirmed | cancelled | Customer before policy cutoff, or authorized staff with reason | Release once; record refund obligation where applicable |

Terminal states `completed`, `cancelled`, `expired`, `rejected` have no outgoing reservation transitions. Corrections require audited financial records or a new booking; they cannot resurrect a released allocation. Staff cannot manually confirm an expired hold or skip payment verification. Customer cancellation after cutoff is denied; staff override requires an audited reason. Completion never happens before service end.

```mermaid
stateDiagram-v2
  [*] --> pending_payment: Deposit required
  [*] --> confirmed: No deposit required
  pending_payment --> pending_verification: Accepted proof before deadline
  pending_payment --> expired: Hold deadline reached
  pending_payment --> cancelled: Authorized cancellation
  pending_verification --> confirmed: Verified deposit before deadline
  pending_verification --> rejected: Review rejection
  pending_verification --> expired: Review deadline reached
  pending_verification --> cancelled: Authorized cancellation
  confirmed --> completed: Service ended
  confirmed --> cancelled: Authorized cancellation
  completed --> [*]
  cancelled --> [*]
  expired --> [*]
  rejected --> [*]
```

## Holds, deadlines and capacity

Proposed initial payment hold: 30 minutes from database creation time, bounded by service start. First accepted proof changes it to a review hold ending at the earlier of submission +24 hours or service start. New deposit bookings require enough lead time to permit review; business policy must disclose the actual deadline. Proof replacement never extends the review deadline. At `now >= deadline`, expiration wins even if the worker has not run. A reviewer must check time again after locks are acquired. Database time is authoritative; no client clock grants an extension.

Pending statuses and `confirmed` consume capacity. Terminal release statuses release it; `completed` keeps historical allocation. Allocations are unique per reservation/bucket with a release marker so retries never decrement twice. Creation, expiration, cancellation and review all use the [database locking protocol](database.md). A late worker may conservatively leave capacity unavailable until reconciliation, but must never allow overbooking. Before admitting a new booking, reconcile due allocations under the same locks.

## Separate payment lifecycle

Payment status values: `not_required`, `unpaid`, `submitted`, `verified`, `rejected`, `refund_due`, `refunded`. Payment records and proof attempts are separate from reservation status. Amounts are nonnegative integer centavos; deposit cannot exceed total. Percentage deposits, if offered, use integer basis points and a documented round-up to the nearest centavo; calculate once on the server and snapshot.

| From | To | Rule |
| --- | --- | --- |
| Creation | not_required / unpaid | Server-calculated deposit determines initial payment state |
| unpaid | submitted | Accepted private proof attached to an eligible hold; never `verified` on upload |
| submitted | verified | Authorized reviewer checks receipt in business wallet and records actual amount/reference; verified amount must cover required deposit |
| submitted | rejected | Reviewer records reason; reservation becomes rejected atomically |
| verified | refund_due | Cancellation/policy or erroneous verification establishes a recorded amount due |
| submitted | refund_due | Payment is later substantiated for an already terminal reservation; no reservation revival |
| refund_due | refunded | Staff records external manual refund amount/reference and audit evidence |
| rejected / unpaid | refund_due | Late settlement is substantiated after rejection/expiry; finance-only correction with evidence |

If submitted proof times out or is cancelled, payment remains `submitted` until reviewed; it does not imply money was absent. Reviewing a terminal booking can reject the proof or record substantiated funds as `refund_due`, never confirm a reservation. No-deposit payments remain `not_required`; optional later balance collection/partial refunds are outside the MVP payment engine. An incorrect verified payment is resolved through a documented correction/refund obligation, not deletion of history. An invalid file before proof acceptance leaves the hold unchanged so a valid file may be retried before deadline. Rejected reservations require a new booking and new capacity check.

Customer funds go directly to the business GCash/Maya account. A screenshot is evidence for review, not proof of settlement. Never infer verified payment from an upload, webhook-free client declaration or matching image alone. Require reviewer attribution, actual amount, method and transaction reference; enforce uniqueness per business/method/reference to prevent reuse. Suspected duplicates are escalated, not silently credited. ReserveNa records manual refunds but never executes them.

## Cancellation, subscriptions and edge cases

Publish cutoff/refund terms before booking and snapshot them. Refunds are manual business obligations; cancellation does not automatically reverse money. Administrative rejection or review timeout with substantiated funds must surface an operator task. No automatic refund promise or unreviewed legal policy is implied.

Subscriptions use `trial`, `active`, `past_due`, `suspended`, `cancelled`. Server entitlement evaluates database time, validity range and an explicit optional grace deadline. Proposed default is no grace. Super Admin manually records plan/renewal/payment evidence; no automatic recurring billing. Business activation and subscription entitlement are independent gates; renewal cannot reactivate a suspended business.

Idempotency prevents replay, not all human duplicate intentions. Retain scoped keys/results for at least 24 hours; a stable client booking-intent UUID is unique per business for the retained reservation lifetime. Warn about similar customer/date/offering bookings but permit legitimate repeats with a new intent. Payload changes under the same key conflict. Retries of transitions cannot double-release capacity or duplicate audit/outbox events. See [API](api.md).

Recheck entitlement/activation within the booking transaction. Lock shared eligibility/configuration rows consistently with admin updates so a simultaneous suspension cannot admit a booking after suspension commits. Concurrent proof, expiry and cancellation serialize; exactly one valid transition wins. Service outages do not extend deadlines implicitly. Failed email is retried independently. Leaked guest tokens are revocable and replaceable after verified recovery; never recover access through a public reservation ID or an unverified matching email.
