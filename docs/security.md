# Security and privacy plan

Commit 03 added certificate and hostname verification, bounded readiness and redacted database failures. Commit 04 locally verifies application role separation, composite tenant keys and runtime RLS over the isolated TLS database. Commit 05 locally verifies asymmetric Auth, narrow profile inserts and membership checks. Hosted access and Storage policy verification remain pending.

## Implemented database boundary

See the [connectivity security contract](database-connectivity.md). Enabled settings require an exact approved host, encoded URL, verify-full and an explicit CA. There is no plaintext option, including in tests. Database secrets enter only through ignored environment files or approved mechanisms, never arguments, VITE settings or build layers. The isolated test network accepts no hosted URL and generates its credentials and CA at runtime. Client-to-endpoint TLS is verified independently of provider-side transport. DSNs/identities are excluded from errors and logs; no hosted credential was used.

API sessions default to read-only, profile synchronization is a narrow read-write transaction, and [local role tests](database-migrations.md) verify restricted SQL access independently of that default. Owner-managed rotation, official CA and explicit authorization remain prerequisites for hosted verification.

## Threat model

| Threat/boundary | Intended control and verification |
| --- | --- |
| Internet client forges tenant ID, role, price or availability | Verified identity plus live tenant membership; server calculations, composite FKs, RLS; negative cross-tenant tests |
| Forged/expired JWT or key-confusion attack | Trusted issuer/JWKS, algorithm allowlist and complete claims checks; tampered/unknown-key tests |
| Concurrent bookings, replays and proof/expiry races | Database locks, guarded allocation functions, unique intents/keys and state guards; concurrent integration tests |
| Public Data API bypasses Go | Unexposed business schema, revoked browser-role privileges, no public privileged RPC; direct anonymous/authenticated API denial tests |
| Malicious/oversized proof, guessed object or leaked signed URL | Private bucket, validation/quarantine, scoped authorized access, short expiry, no log/referrer leakage |
| Stolen guest link or account | High-entropy scoped/revocable capability, bounded expiry, recovery verification, no URL query tokens; privileged account MFA |
| Injection, XSS, CORS abuse and denial of service | Parameterized SQL, strict validation/escaping/CSP, exact origin allowlist, body/time/rate limits |
| Insider misuse, backup loss or secret leak | Least privilege, audit trails, secret scanning/rotation, private backups and restore drills |
| Cross-tenant personal-data leakage or excessive retention | Tenant-scoped customer records, data minimization, purpose-based retention and audited deletion |

## Authentication and key management

See the [implemented configuration, cache policy and hosted prerequisites](authentication.md).

Use Supabase Auth user access JWTs with asymmetric signing keys. Configure trusted issuer, expected audience and JWKS URL server-side; never fetch a token-provided URL or accept `none`/unexpected algorithms. Validate signature, `iss`, `aud`, `exp`, `nbf` when present, valid subject and bounded clock skew. API/publishable/secret keys are not user identity tokens. Legacy shared-secret projects require an explicitly reviewed migration/verification decision, not a silent fallback to decoding tokens.

Cache JWKS per trusted issuer with bounded lifetime aligned with provider rotation guidance. A missing `kid`/unknown key triggers one rate-limited refresh with concurrent request coalescing, then fails closed. Test overlapping key rotation, stale cache, provider outage and key revocation. Never allow an outage to make unsigned/unknown-key tokens acceptable. Known keys may be used only within the configured cache validity; expiration of that validity without refresh fails closed. Emergency revocation includes cache invalidation and an operator playbook. Short-lived access tokens still have a revocation window; sensitive platform actions require current account/grant checks and MFA/step-up where supported.

For an SPA, use the supported Supabase session flow, restrictive CSP, escaped content and audited dependency choices; never log access/refresh tokens. Restrict Auth redirect URLs. If cookies are later introduced, specify Secure/HttpOnly/SameSite and CSRF protection before enabling cookie-authenticated mutations. CORS is not authentication and does not protect against non-browser requests.

## Authorization and database access

Memberships and platform grants are server-side records. Owners/staff are scoped to a business; no global owner claim is sufficient. Default deny every action; resolve the business from the actual resource, not only the URL. Recheck membership and eligibility within sensitive mutation transactions so revocation/suspension races have defined ordering. Staff payment review is an explicit capability; Super Admin access is separate and audited.

Put protected business tables/functions in a schema not exposed to Data API. Revoke `anon`, `authenticated` and PUBLIC access/default privileges. The local baseline enables RLS for the non-owner runtime and leaves ownership with the migrator. Use transaction-local tenant context after authentication and membership checks, and keep that context off pooled sessions between transactions. Separate migration-owner, constrained runtime, storage integration and operational worker privileges. Runtime must have no superuser, BYPASSRLS, table ownership or DDL rights. Database functions that maintain invariants have narrow execute grants, fixed safe search paths and no unchecked cross-tenant arguments. No broad browser-callable security-definer escape hatch.

Disable unnecessary Data API surfaces during an authorized infrastructure milestone, or explicitly restrict exposed schemas/grants. If any public read model is later exposed, prove it contains no protected data and cannot mutate underlying tables. RLS is defense in depth alongside Go checks and composite FKs. Test policies using actual runtime/browser database roles; testing as owner/service role can mask policy defects. Backend storage credentials may bypass storage RLS depending on provider capabilities: isolate them to the storage adapter and authorize every object action before provider access.

## Guest capability and file security

Generate at least 256 random bits for each tracking token using a cryptographic RNG, store only its hash with reservation scope, expiry and revocation, and compare safely. Proposed expiry is service end +90 days; disclosure and deletion policy must approve this duration. Rotation revokes prior tokens. Public references/UUIDs are not secrets. Recovery sends a new capability only after verified access to the original contact channel; generic responses prevent contact enumeration. Matching a typed email or logging in with an unverified address never claims guest history.

Deliver tracking links with a fragment, consume it into memory, immediately clear it from browser history, and call the API with the Guest authorization scheme. Set a restrictive Referrer-Policy, no-store responses and no third-party scripts/analytics on tracking/proof pages. Encryption for temporary idempotent replay/outbox delivery is distinct from the long-term hash and uses a backend managed key; purge the encrypted delivery payload once no longer required. Do not retain plaintext tokens in telemetry.

Payment proofs use a private bucket and opaque server-generated tenant/reservation object keys. Proposed allowlist: JPEG, PNG and PDF, maximum 5 MiB. Validate declared type, actual magic bytes, size, decode/structure, safe filename and checksum; reject executable/polyglot/encrypted or malformed documents. Strip image metadata and re-encode images. Quarantine files until safe validation/malware checks complete; do not serve unscanned documents inline. Select the concrete scanning approach before enabling PDF in production; otherwise launch with validated image-only proofs and document that scope change. Stream bounded uploads through Go, clean orphan/quarantine files, and attach metadata only to eligible reservations.

Authorize every signed read URL request against live tenant membership/payment-review permission or a deliberately limited customer rule. Proposed URL TTL is 120 seconds. Signed URLs are bearer capabilities until expiry; never log them or render active document content in the application origin. Use safe download headers and isolated preview behavior. Retain/revoke/delete proofs according to approved retention policy; object storage is not the financial ledger.

## Application, audit and secrets

Use parameterized sqlc queries; allowlist dynamic sorts, validate bounded integers/dates/text, reject unknown write fields and enforce body/timeout limits. Use exact allowed HTTPS origins in production; never combine wildcard CORS with credentials. Rate-limit by appropriate IP/principal/business buckets, with stricter controls for public booking, recovery, token lookup and uploads. Initial single-instance memory limits are insufficient for multiple instances; deploy a shared database/gateway limiter before scaling. Bound work per request and per tenant to limit noisy-neighbor abuse.

Audit material writes in the domain transaction with actor type/ID, tenant, target, action, reason, timestamp, safe before/after fields and correlation ID. Record denied access/security events separately with rate limiting. Runtime cannot update/delete audit records. Retention erasure requires a separate audited maintenance path; append-only does not justify indefinite personal-data storage. Redact passwords, JWTs, guest tokens, idempotency keys, signed URLs, database connection strings, proof content, full wallet references and unnecessary contacts from logs/errors.

Only sanitized placeholders enter Git. Backend secrets belong in ignored local environment files or a production secret manager, never browser `VITE_*` settings, images or CI logs. Maintain separate environments and rotation ownership. The original supplied prompt contains a database credential and is preserved locally but ignored under `/prompts/`. Rotate that credential before future use and check any separately shared copies; do not access the external database as part of this task. Ignoring a file prevents accidental staging but is not encryption or revocation.

## Philippine privacy considerations and retention

Before launch, map ReserveNa/business controller and processor roles for each processing purpose, document lawful basis and notices, minimize data collection, arrange processor/vendor agreements, assess cross-border hosting, appoint accountable privacy ownership and determine applicable NPC registration/DPO obligations. Provide access, correction, objection and erasure workflows with verified identity; avoid mandatory marketing consent for booking. Treat proofs as potentially sensitive even when not legally classified as sensitive personal information. Obtain qualified privacy review rather than claiming compliance from this plan.

Proposed working retention schedule: guest access expires 90 days after service end; proofs purge 90 days after terminal reservation/refund resolution; encrypted replay responses purge after the >=24-hour idempotency window; temporary upload/quarantine orphans purge within 24 hours; operational logs retain 30 days; outbox delivery secrets purge after delivery. Reservation/payment/audit/customer record periods remain a prelaunch legal/accounting decision with purpose-specific limits. No production launch until a complete approved schedule, deletion jobs, legal-hold procedure and access policy exist. Stop new marketing use on withdrawal; lawful required accounting evidence may need separate restricted retention.

Deletion must cover primary records, proof objects, exports and processor copies, with documented backup expiry. Backups may not support immediate selective erasure: restrict use, expire under schedule and reapply deletion tombstones after restore. Maintain an incident response owner, evidence preservation and notification assessment; qualifying breach notifications may have a 72-hour requirement under NPC rules. Confirm applicability promptly with the privacy lead, not a blanket assumption that all incidents have the same legal trigger.

## Prelaunch security verification

Test JWT forgery/claims/rotation/outage; every role and tenant boundary; direct Data API and SQL denials; unauthorized signed URL requests; guest token entropy/revocation/recovery; replay and malicious uploads; SQL injection/XSS/CORS; rate limits; redaction; all reservation/payment races; backup restoration and deletion reapplication. Scan dependencies and candidate Git content for secrets. Threat-model changes need tests for the changed trust boundary. No security or privacy certification is asserted by these documentation checks.

## Official references (reviewed 2026-12-10)

- [Supabase JWT signing keys](https://supabase.com/docs/guides/auth/signing-keys) â€” verification and key-rotation guidance.
- [Supabase Data API security](https://supabase.com/docs/guides/api/securing-your-api) â€” grants, RLS and exposed-schema controls.
- [Data Privacy Act of 2012](https://privacy.gov.ph/data-privacy-act/) and [implementing rules](https://privacy.gov.ph/implementing-rules-regulations-data-privacy-act-2012/) â€” accountability and privacy obligations.
- [NPC breach reporting](https://privacy.gov.ph/pips-and-pics/breach-reporting/) â€” notification assessment and process.
