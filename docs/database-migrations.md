# Migrations, sqlc and database roles

Commit 04 uses Goose 3.30.2, sqlc 1.31.1, PostgreSQL 17.7 and the existing Go 1.27.5/pgx v5.13.0 toolchain. Docker images for the runner, database and generator are pinned by digest. The seven Commit 04 migrations in [backend/database/migrations](../backend/database/migrations) create the [application schema](database.md). Commit 05 adds 00008_auth_identity for read policies, the membership view and narrow profile inserts. Its Down revokes those privileges and removes its policies and view without deleting profile rows. They contain no application seed data and require no PostgreSQL extensions.

## Windows PowerShell workflow

Run from the repository root. The first command creates a unique internal Compose project, provisions disposable identities, verifies version status before and after each change, applies all migrations, checks a repeat apply, rolls back to version zero, reapplies, then runs the race-enabled suite. It removes the project's network, containers and fixture volume on exit.

```powershell
$bash = 'C:/Program Files/Git/bin/bash.exe'
& $bash './backend/scripts/test-integration.sh'
& $bash './backend/scripts/sqlc.sh' generate
& $bash './backend/scripts/sqlc.sh' check
```

Linux and CI run the same scripts with `bash`. The generator copies only migrations, queries and configuration into a temporary directory and runs without container networking. The generated package uses `pgtype.UUID`, `Date`, `Timestamptz` and nullable pgx types as needed, `int64` for money and bytes for JSONB. Commit generated Go files with their source SQL. CI regenerates to a scratch directory and compares the result.

For individual migration commands, create a fresh disposable project. `down` drops all application data in this project. The bootstrap command is run once per fixture.

```powershell
$project = "reservena-migration-$([guid]::NewGuid().ToString('N'))"
try {
    docker compose -p $project -f compose.test.yaml up -d --build --wait postgres-test
    if ($LASTEXITCODE) { throw 'Isolated database startup failed' }
    foreach ($action in 'bootstrap','status','up','status','down','status','up','status') {
        docker compose -p $project -f compose.test.yaml run --rm --no-deps runner migrate-local $action
        if ($LASTEXITCODE) { throw "Isolated migration action failed ($action)" }
    }
} finally {
    docker compose -p $project -f compose.test.yaml down --volumes
}
```

Goose stores versions in `reservena_migrations.goose_db_version`. Each migration is transactional, and concurrent version changes serialize under a PostgreSQL session advisory lock. The runner bounds command, lock and statement waits. On failure it reports a fixed error or SQLSTATE. The version schema survives a full Down so the same database can be checked and reapplied. Down runs in reverse dependency order and is destructive. Hosted rollback requires a separately reviewed recovery procedure, compatibility assessment, backups and explicit approval.

## Local identities and RLS

| Identity | Scope |
| --- | --- |
| `reservena_test` | Isolated fixture administrator. Provisions roles and test infrastructure only. |
| `reservena_migrator` | Owns application and migration-history objects and can create schemas in the isolated database. Has no superuser, role-creation, database-creation or BYPASSRLS flags. Table ownership exempts its queries from ordinary RLS. |
| `reservena_runtime` | Read-only session default with designated SELECT grants. Profile sync is the single read-write operation and can insert only the subject ID and fixed initial name. No ownership, DDL, profile updates, role inheritance, database CREATE/TEMP or migration-history access. |
| `reservena_diagnostic` | Connectivity checks such as `SELECT 1`; no application schema grants. |

The fixture admin revokes PUBLIC grants on the disposable database and its `public` schema. Application migrations revoke PUBLIC access and default table/sequence privileges for the private schema and revoke PUBLIC execute on the timestamp trigger function explicitly. Schema and relation grants are separate. All 19 tables enable RLS. The runtime has tenant-scoped SELECT policies on permitted tables, and the remaining tables have no runtime grants or policies. The runtime can also query the owner-backed security-barrier view that projects public fields from verified active businesses.

Go binds the verified subject using transaction-local reservena.user_id, checks active membership, and then sets reservena.business_id for a scoped read. Restrictive RLS policies require both the matching tenant selector and active subject membership. The subject-filtered projection supports membership enumeration for the current account. Both settings disappear at transaction end. Direct SQL credentials can choose session settings, so verified identity and operation authorization in Go remain mandatory. Supabase auth.uid() is unavailable implicitly on a pgx connection. The actual runtime login is used in local role tests.

## Hosted prerequisites

Hosted connectivity and schema deployment are pending. The owner must rotate the exposed credential, supply an official CA, approve the role and Data API exposure plan and authorize a read-only verification separately. A migration requires separate explicit approval, a verified target, a reviewed provisioning script and existing grant audit, backup/restore rehearsal, provider-role and pooler compatibility checks, an isolated migration identity with a session-preserving route, and a tested version/rollback plan. Revoke direct browser grants, verify `reservena` is outside exposed schemas and exercise actual hosted-role denials on an approved nonproduction target before release. Do not copy local fixture identities, generated credentials or superuser setup to hosted configuration. The API starts without invoking Goose.
