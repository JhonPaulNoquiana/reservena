# Backend (planned)

No Go module, handlers, migrations, or SQL exists in Commit 01. Plan a Go modular monolith using Chi, pgx/v5, sqlc and Goose, with a versioned REST/OpenAPI contract. See [architecture](../docs/architecture.md), [database](../docs/database.md), and [security](../docs/security.md).

Future layout: `cmd/api`, `internal/platform`, `internal/<domain>`, `db/migrations`, `db/queries`, and `api/openapi.yaml`. These directories are proposals, not generated scaffolding. Keep domain rules independent of HTTP handlers; use explicit transaction boundaries and generated parameterized queries.
