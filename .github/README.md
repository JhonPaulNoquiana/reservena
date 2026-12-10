# GitHub configuration (planned)

No Actions workflows are implemented yet. Future pull-request CI will run formatting, lint, strict TypeScript checks, Go tests, isolated PostgreSQL integration tests, frontend tests, production builds, OpenAPI validation, dependency/secret checks, and relevant Playwright journeys. See [deployment](../docs/deployment.md).

Use least-privilege workflow permissions. Never expose secrets to untrusted fork jobs. Production deployment requires an explicitly authorized release and protected environment; no pipeline may implicitly apply migrations to an external database.
