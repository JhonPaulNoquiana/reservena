# REST API contract and plan

## Implemented: liveness (Commit 02)

`GET /api/v1/health` is public and returns 200 with `Content-Type: application/json; charset=utf-8`, `Cache-Control: no-store` and a validated/generated `X-Request-ID`. It uses the existing success envelope rather than introducing an unwrapped exception:

```json
{"data":{"status":"ok","service":"reservena-api"},"request_id":"example-request-02"}
```

`service` defaults to `APP_NAME=reservena-api`. The ReserveNa development indicator deliberately accepts this expected service identifier only; changing APP_NAME is not a supported way to rename this frontend's backend. This checks application liveness only, never database readiness. CORS permits exact configured origins, GET preflights and Content-Type/X-Request-ID request headers, without browser credentials. Unknown routes return JSON problem 404; unsupported health methods (including HEAD) return JSON problem 405 with `Allow: GET`. Recovery returns a redacted JSON problem 500. Problems include `type`, `title`, `status`, `code`, `detail`, `request_id`, with `application/problem+json; charset=utf-8` and no-store.

## Implemented: readiness (Commit 03)

`GET /api/v1/ready` is public and independent of liveness. A successful bounded database Ping returns 200 and the success envelope `{"data":{"status":"ready"},"request_id":"..."}`. Explicitly disabled development returns problem 503 with code `database_disabled` and detail `Database connectivity is disabled.`; enabled database failure/timeout returns problem 503 with code `not_ready` and detail `The service is not ready.`. The error response follows the existing problem convention rather than inventing a second error envelope. All three states set Cache-Control: no-store; success uses application/json and failures use application/problem+json, both UTF-8. No hostname, identity, connection count, certificate or driver error is returned. Health stays 200 during a database outage. Readiness does not yet validate an application schema.

The separate /health/live and /health/ready aliases, OpenAPI and every business route remain deferred. Both health routes remain independent of Auth. The account endpoints below require a verified user token.

Version all business endpoints under `/api/v1`. Publish an OpenAPI contract in a later milestone; the future inventory is not an executable specification. Go owns all writes and sanitized public reads. Use HTTPS outside local development.

## Implemented account endpoints (Commit 05)

| Method and path | Response data |
| --- | --- |
| GET /api/v1/auth/me | Subject UUID, application display name, active platform capabilities |
| POST /api/v1/auth/profile/sync | Same profile envelope after idempotent creation. An empty request body is required |
| GET /api/v1/auth/memberships | Current subject's active memberships with business UUID, name, role and permissions |
| GET /api/v1/auth/memberships/{businessId} | Membership after checking the requested tenant and setting database context |

Success uses HTTP 200 and the existing data/request_id envelope. Responses are no-store. Missing or invalid credentials return 401 with a Bearer challenge. Insufficient membership or disabled profile returns 403. A verified subject with no application profile receives 404/profile_missing; it can synchronize once and retry the read. An invalid business UUID or profile body returns 400. The sync limiter returns 429. Disabled Auth or database lookup failure returns 503 with a safe problem envelope. Approved account preflights accept the Authorization header and allow POST only on profile sync.

## Authentication and permissions

User requests use `Authorization: Bearer <Supabase user access JWT>`; Go validates it and resolves memberships/grants. Guest reservation operations use `Authorization: Guest <tracking-token>` with a single-reservation scope. Public creation requires no account and is rate limited. Never put credentials or guest tokens in query parameters or logs. Use generic 404 responses for inaccessible tenant/guest resources to limit enumeration. Supabase API keys are not user access JWTs.

`Owner` means an active membership for that business. `Staff` means an active membership with the required capability. `Admin` means an explicit active platform grant. Billing suspension may block new bookings, but cannot block resolution of existing bookings as described in [business rules](business-rules.md).

## Proposed routes

| Method and route | Authority | Purpose |
| --- | --- | --- |
| GET /businesses | Public | Basic opt-in active-business discovery; query/category filters |
| GET /businesses/{slug} | Public | Sanitized public profile and booking instructions |
| GET /businesses/{slug}/offerings | Public | Active public offerings |
| GET /businesses/{slug}/availability | Public | Advisory availability for offering/date range |
| POST /businesses/{slug}/reservations | Public/account; idempotency required | Create guest/account booking with server price/capacity checks |
| GET /reservations/{id} | Own account or scoped Guest | Safe tracking; no other customer's details |
| POST /reservations/{id}/cancel | Own account/scoped Guest; idempotency | Cancel subject to snapshot policy |
| POST /reservations/{id}/payment-proofs | Own account/scoped Guest; idempotency | Bounded multipart upload; never payment verification |
| POST /guest-access/recovery | Public, throttled | Generic acknowledgement; send recovery only to previously verified contact |
| GET /me/reservations | Authenticated | Explicitly linked own bookings only |
| POST /owner/businesses | Authenticated; idempotency | Create draft with initial owner atomically |
| PATCH /owner/businesses/{businessId} | Owner | Profile/branding and draft slug edits |
| POST /owner/businesses/{businessId}/submit-review | Owner; idempotency | Submit complete onboarding |
| GET, POST /owner/businesses/{businessId}/memberships | Owner | List/invite scoped staff |
| PATCH, DELETE /owner/businesses/{businessId}/memberships/{id} | Owner | Update/revoke permissions; last-owner guard |
| GET, POST /owner/businesses/{businessId}/offerings | Owner | List/create catalog |
| PATCH /owner/businesses/{businessId}/offerings/{id} | Owner | Update/archive; no historical price rewrite |
| GET, PUT /owner/businesses/{businessId}/availability | Owner | Read/update pools, rules and exceptions with version check |
| GET /owner/businesses/{businessId}/booking-link | Owner/Staff | Canonical public URL and QR representation |
| GET /owner/businesses/{businessId}/reservations | Owner/Staff | Tenant-filtered work queue |
| GET /owner/businesses/{businessId}/reservations/{id} | Owner/Staff | Reservation detail |
| POST /owner/businesses/{businessId}/reservations/{id}/cancel | Owner/Staff; idempotency | Reasoned administrative cancellation |
| POST /owner/businesses/{businessId}/reservations/{id}/complete | Owner/Staff; idempotency | Complete after service end |
| POST /owner/businesses/{businessId}/payments/{id}/review | Owner/payment-review Staff; idempotency | Verify/reject proof and transition reservation atomically |
| POST /owner/businesses/{businessId}/payments/{id}/refund-records | Owner/payment-review Staff; idempotency | Record substantiated refund due or completed external refund |
| POST /owner/businesses/{businessId}/payment-proofs/{id}/access | Owner/payment-review Staff | Authorize short-lived signed read URL |
| GET /owner/businesses/{businessId}/customers | Owner/Staff | Tenant customer search/history |
| GET /owner/businesses/{businessId}/analytics | Owner/Staff | Tenant aggregates with business-local date boundaries |
| GET /owner/businesses/{businessId}/subscription | Owner | Entitlement and expiry |
| GET /owner/businesses/{businessId}/audit-events | Owner | Tenant-safe audit history |
| GET /admin/businesses | Admin | Verification queue |
| POST /admin/businesses/{businessId}/activation | Admin; idempotency | Verify/activate/suspend with reason |
| PUT /admin/businesses/{businessId}/subscription | Admin; idempotency | Record manual plan/renewal/suspension |
| GET /admin/audit-events | Admin | Audited platform investigation |

Future health endpoints `/health/live` and `/health/ready` are planned outside API versioning and will disclose no secrets. Invite redemption, auth registration and account recovery use Supabase Auth with validated redirects; they do not create implicit business membership. Implement precise subresources and schemas in OpenAPI before coding their handlers.

## Request and response conventions

Use JSON with `snake_case` fields; reject unknown write fields, bound body sizes, validate Zod forms and authoritative Go inputs independently. UUIDs are opaque identifiers. Instants use RFC 3339 UTC `Z`; business dates use `YYYY-MM-DD` plus a documented business timezone. Money fields end in `_centavos` and are bounded integer values within JavaScript safe-integer range; currency is `PHP`. No client-supplied totals or role names confer authority.

Create example (illustrative placeholders only):

```json
{
  "booking_intent_id": "00000000-0000-4000-8000-000000000001",
  "offering_id": "00000000-0000-4000-8000-000000000002",
  "service_date": "2027-01-15",
  "quantity": 1,
  "customer": { "name": "Example Customer", "email": "customer@example.invalid" }
}
```

Time-based bookings instead identify server-published slot IDs; the server computes all required buckets. Successful creation returns `201`, `Location`, and `{"data": {...}, "request_id": "..."}` including server totals, deadlines, policy summary and, for guests, a newly generated tracking token. Never return proof storage keys, other customers' contact data or full wallet references on public discovery routes. Tracking responses use `Cache-Control: no-store`.

Lists return `data` and `page: {next_cursor, has_more}`; opaque cursors encode a stable `(created_at,id)` boundary and validated filter context. Default limit 20, maximum 100. Bound availability/date windows (proposed maximum 31 days per request); allowlist filters and sorts. No unbounded export endpoint in the MVP.

Updates use a resource version/`If-Match` contract; stale edits return `412`. Do not expose arbitrary reservation status PATCH: use guarded action routes. Deletes archive business resources with booking history rather than erasing financial records.

## Errors and status codes

Use `application/problem+json` with a stable machine `code`, HTTP `status`, safe `title`/`detail`, `request_id`, and optional field errors. Never return SQL, tokens, storage keys or stack traces.

```json
{
  "type": "urn:reservena:problem:capacity-unavailable",
  "title": "Requested capacity is unavailable",
  "status": 409,
  "code": "capacity_unavailable",
  "detail": "Choose another date or quantity.",
  "request_id": "example-request-id"
}
```

| Status | Convention |
| --- | --- |
| 200 / 201 / 204 | Read/update success, created, successful no-body operation |
| 202 | Generic asynchronous recovery acknowledgement |
| 400 / 422 | Malformed syntax versus valid syntax with invalid fields/business input |
| 401 / 403 / 404 | Invalid/missing credentials, forbidden known operation, absent/inaccessible resource |
| 409 | Capacity conflict, invalid transition, duplicate intent/reference, changed idempotent payload or operation still in progress |
| 412 | Stale resource version |
| 413 / 415 | Upload/body too large or unsupported content |
| 429 | Rate limit with Retry-After |
| 500 / 503 | Redacted unexpected error or temporary dependency failure; retry guidance where safe |

## Idempotency and duplicate protection

Require `Idempotency-Key` (random >=128-bit value, bounded length) on reservation creation, proof submission, lifecycle/payment actions and administrative financial writes. Scope by business + route + authenticated principal; guest creation uses business + public-create route + key because no account principal exists. For guest tracking actions use the reservation capability identity. Treat keys as secrets and redact them; do not accept predictable keys as tracking credentials.

Hash canonical validated payload (including file checksum for proof uploads). Same key/hash replays the original successful response without repeating side effects; changed payload returns `409 idempotency_conflict`. In-flight duplicates wait boundedly or return `409 operation_in_progress` with Retry-After. Rolled-back transient failures may retry; committed results replay for at least 24 hours, subject to reauthorization for authenticated/scoped operations.

The guest creation replay contains a tracking secret: retain its response encrypted with a backend-only managed key for the replay window; never store plaintext tokens. Encrypted outbox payloads may carry the guest delivery secret until email delivery, then are scrubbed. Stable unique booking-intent UUIDs prevent duplicate creation after idempotency expiry; after expiry, duplicate intent returns a safe conflict and recovery path, never an unauthenticated tracking secret. Reusing an intent does not extend deadlines. Unique event IDs prevent repeated mutation/outbox insertion, and reservation versions prevent stale transitions. See [database protocol](database.md).
