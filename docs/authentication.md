# Authentication and account access

ReserveNa uses Supabase Auth for email and password, confirmations, recovery and session refresh. The React app uses the official Supabase client with PKCE. Go verifies the resulting access token and reads application identity and permissions over TLS PostgreSQL. Passwords travel from the browser to the Auth provider, and business data travels through the ReserveNa API.

## Local and hosted configuration

| Setting | Purpose |
| --- | --- |
| VITE_API_BASE_URL | Approved API base, for example an HTTPS origin with the /api/v1 path |
| VITE_SUPABASE_URL | Supabase project origin, or a loopback QA endpoint in development |
| VITE_SUPABASE_PUBLISHABLE_KEY | Public sb_publishable_ key, never a secret, service-role token or database credential |
| AUTH_ENABLED | false for credential-free development. true requires configured PostgreSQL. Required in staging/production |
| SUPABASE_URL | Trusted HTTPS project origin. Go derives the issuer and /auth/v1/.well-known/jwks.json from it |
| AUTH_JWT_ALGORITHM | ES256 by default or explicitly RS256 |
| AUTH_HTTP_TIMEOUT | Bounded end-to-end JWKS timeout from 1s to 5s, default 2s |
| AUTH_JWKS_CACHE_TTL | Application key lifetime from 15s to 10m, default 5m |

The hosted setup requires an asymmetric signing key matching the backend algorithm, the authenticated audience, confirm-email enabled, anonymous access disabled for this flow, and exact redirect allowlists. Add each approved application's /auth/callback URL, including local development only for a designated development project. Set the canonical Site URL, email templates, SMTP, delivery rate limits, recovery expiry, password strength policy (at least 12 characters), and privileged-account MFA under separate authorization. PKCE links must be opened in the browser that requested them. The app strips callback parameters from browser history, uses a no-referrer policy, and enters password update only after the provider’s recovery event.

The SDK stores one session and PKCE verifier in browser storage so the SPA can restore sessions after reload. The application stores no additional tokens or passwords. Same-origin JavaScript can access SDK-managed storage, so a deployment requires a reviewed CSP and dependency hygiene. Access tokens go only to the configured ReserveNa API origin with redirects rejected. An expired or rejected API session hides account data and requires sign-out and sign-in. The client does not replay mutations on 401. Logout clears account caches. Tenant results use subject and business identifiers in query keys.

## Verification and authorization

Go checks an explicitly configured ES256 or RS256 algorithm, signature, exact issuer and the authenticated audience. It also checks expiration, issued-at, optional not-before, token type, authenticated role, a nonanonymous user and UUID subject/session ID. The bounded JWKS cache coalesces concurrent requests, rejects redirects and refreshes for unknown keys at most once per ten seconds. Expired cache entries cannot verify requests during an outage. A successful refresh replaces the entire key set. Follow Supabase's overlap and edge-cache guidance before retiring a key; algorithm changes require coordinating provider activation with deployment. Invalidate application caches by restarting instances during emergency response, and account for provider edge caching and access token lifetime when evaluating revocation.

Profile synchronization is idempotent on the verified subject UUID. It inserts the fixed initial display name and preserves the existing profile, including disabled/anonymized lifecycle states. Profile reads and platform grants are subject-scoped. No Auth schema foreign key is needed in ordinary PostgreSQL. Hosted account deletion and deactivation synchronization remain an explicit operations requirement.

| Role | Implemented permissions |
| --- | --- |
| Guest | Public welcome page and operational endpoints |
| Authenticated customer | Read or synchronize own active profile and inspect own membership list |
| Business staff | Read access for each active assignment. Payment-review capability only where explicitly granted |
| Business owner | Read, management and payment-review capabilities for each active assignment |
| Super Admin | Explicit active platform capability for own subject. Tenant access still requires membership |

The capabilities describe access that future business operations must enforce. This milestone exposes no business mutations or administrator provisioning endpoint. An operator must provision or revoke platform grants under a reviewed, audited procedure, independently of registration. Use an approved fixture owner to seed local tests.

Go starts a bounded transaction, binds the verified subject locally, loads an active profile and checks membership for the requested business before setting the tenant selector. Scoped queries run on that transaction. RLS requires both the tenant selector and active membership for the subject. The account membership view projects only the bound subject's active memberships and names, and uses owner privileges to evaluate that filter. The runtime can insert only its bound profile's ID and fixed name. It has no membership/grant writes, profile updates, DDL, digest reads, or schema ownership. Default sessions remain read-only and only profile sync opens a read-write transaction. A party controlling runtime SQL can set both selectors, so DB credentials must remain server-side.

Profile sync has a per-subject, bounded per-process limit of 10 attempts per minute. Provider quotas cover registration, login and recovery. Production-scale limits, CSP, provider policies, monitoring, account lifecycle, and privileged MFA require verification with deployment and operational owners.

## Startup and verification

For credential-free development use the default Docker Compose stack. For reproducible browser QA with the SDK and controlled responses, run from frontend in two PowerShell terminals:

    node tests/fixtures/auth-browser.ts

    $env:VITE_API_BASE_URL='http://127.0.0.1:15432/api/v1'
    $env:VITE_SUPABASE_URL='http://127.0.0.1:15432'
    $env:VITE_SUPABASE_PUBLISHABLE_KEY='sb_publishable_browser_fixture'
    npm run dev

Open http://localhost:5173/login. The loopback fixture responds only with synthetic account and business data. Its example email is fixture@example.invalid and the initial test password is fixture-password-1. It uses verify-fixture-code and recovery-fixture-code in the callback for fixture confirmation/recovery. No real mail is sent. Backend tests separately use generated signing keys and the disposable TLS database. For migration and backend commands see [migrations](database-migrations.md) and [backend verification](../backend/README.md).

Hosted verification is blocked pending owner-confirmed credential rotation, an official DB CA, verified project configuration and separate authorization for each hosted check. Read-only database diagnostics, Auth account/email actions and migration or role changes have separate approval and verification steps. Run hosted profile sync only after the migration and least-privilege runtime grants have been approved and applied.

[Supabase signing keys](https://supabase.com/docs/guides/auth/signing-keys) · [PKCE flow](https://supabase.com/docs/guides/auth/sessions/pkce-flow) · [Redirect URLs](https://supabase.com/docs/guides/auth/redirect-urls)
