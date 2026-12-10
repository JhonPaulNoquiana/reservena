# ReserveNa

**Book local. Book easy.**

Ayaw nag hulat, ReserveNa!

ReserveNa is a planned commercial B2B2C subscription reservation SaaS and future local business discovery marketplace. It initially serves lechon, catering, and food reservation businesses in Cebu City, Philippines. Currency is PHP; the default business timezone is Asia/Manila.

The product aims to replace fragmented reservation messages with shareable booking pages, controlled capacity, guest tracking, and clear manual payment verification. Businesses receive payments directly through their own GCash or Maya accounts. ReserveNa will neither hold nor transfer customer funds in the MVP.

## Status

Commit 01 establishes documentation and configuration only. No frontend, API, authentication, schema, migrations, reservation engine, deployment, or CI pipeline is implemented. Every feature, endpoint, entity, and operational procedure below is **planned** unless explicitly described as a documentation artifact.

## Planned stack

| Layer | Technology |
| --- | --- |
| Frontend | React, Vite, strict TypeScript, Tailwind CSS, shadcn/ui, TanStack Query, React Hook Form, Zod |
| Backend | Go, Chi, pgx/v5, sqlc, Goose, REST with OpenAPI |
| Infrastructure | Supabase PostgreSQL, Auth and Storage; Docker Compose; GitHub Actions |
| Testing | Go testing, Testify where useful, Vitest, Playwright |

Choose stable, mutually compatible versions from official sources when implementation begins; no dependencies or lockfiles exist yet. Go owns business logic and authorization in a modular monolith. Browsers never write protected business tables directly.

## Repository

```text
reservena/
  frontend/README.md
  backend/README.md
  docs/
    requirements.md
    architecture.md
    database.md
    api.md
    security.md
    business-rules.md
    deployment.md
    roadmap.md
  prompts/commit-01.md       # original local prompt; ignored for secret safety
  .github/README.md
  .gitignore
  .editorconfig
  .env.example
  AGENTS.md
  README.md
  UI.md                     # pre-existing UI guidance
```

The original prompt remains locally unchanged. The entire `prompts/` directory is ignored because the supplied prompt contains a credential. Do not force-add it. Rotate the exposed credential before any future use; Git ignore rules do not revoke credentials. A sanitized archival prompt requires a separate decision because this task requires preserving the original.

## Documentation

- [Requirements and acceptance criteria](docs/requirements.md)
- [Architecture and module boundaries](docs/architecture.md)
- [Database integrity and concurrency](docs/database.md)
- [API contract conventions](docs/api.md)
- [Security and privacy](docs/security.md)
- [Business rules and state machines](docs/business-rules.md)
- [Deployment and operations plan](docs/deployment.md)
- [20-commit roadmap](docs/roadmap.md)
- [Agent engineering instructions](AGENTS.md)

## Development workflow

Read requirements and the affected domain documents before changes. Keep one scoped milestone at a time; update contracts and acceptance criteria together. Use short-lived branches and Conventional Commits. Run applicable formatting, lint, type, unit, integration, build, and browser checks once implementation exists. Never automatically commit, push, deploy, provision resources, or modify an external database.

## Setup (pending implementation)

There are no runnable setup commands yet. A later milestone will select tool versions, create the frontend and Go modules, add local Docker Compose services, and implement health checks and CI. Use separate local/staging/production credentials and synthetic local data. The placeholder [.env.example](.env.example) is a proposed configuration inventory, not a working environment. Production database TLS must use certificate verification; its local `sslmode=disable` examples must never be reused in production.
