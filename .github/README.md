# GitHub verification

[ci.yml](workflows/ci.yml) runs on main pushes and pull requests targeting main, with separate frontend/backend jobs, dependency caching, bounded runtimes, contents:read permissions and cancellation of superseded checks. Official Actions are pinned to verified release commit SHAs. It installs no deployment integration and uses no secrets.

Frontend: npm ci, Prettier, ESLint, strict typecheck, Vitest and build using a public non-routable HTTPS example URL. Backend: download/verify/tidy dependencies, verify gofmt, vet, unit/HTTP tests, Linux race detector and build to runner temporary storage. Local commands match the workflow. Go 1.27.5 comes from go.mod; Node is pinned to 24.24.0.

The workflow has been inspected locally but has not run on GitHub during this task. Production deployment, external database changes and repository settings changes are not configured or authorized.

Commit 03 adds a separate database-integration job running the same isolated Docker script as local verification, with pinned PostgreSQL/Go, generated ephemeral test credentials/CA and race detection. It never uses Supabase secrets or a hosted URL. Cleanup targets only the dedicated integration project. Backend builds now cover both api and dbcheck. Remote workflow execution is still unverified.
