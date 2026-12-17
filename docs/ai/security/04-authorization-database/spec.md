# Authorization and database security

Approved on 2026-12-17.

## Context

The HTTP handlers resolve the signed-in account server-side. The post and
comment update and delete queries constrain writes by both resource ID and
author ID. Integration tests exercise denial when a different user attempts
these operations. The Compose migration, seed and application services
currently reuse the same PostgreSQL login settings.

## Goals

Enforce least privilege for the application database login. Verify access,
ownership and schema integrity during normal HTTP workflows and direct
database authorization checks.

## Non-goals

User-facing moderator roles, additional features and migration of legacy
demo data are outside this cycle.

## Requirements

Use the authenticated account as the actor for private actions. Preserve
public reads and enforce ownership for author-only operations. Assign
the application and demo seed logins only the table and sequence
privileges necessary for their respective operations. Keep bootstrap
administration and schema ownership separate from both logins.

Provision the four logins on a fresh PostgreSQL volume and reconstruct the
demo data using the existing seed workflow. Document the clean database
prerequisite and the reset procedure before the rollout.

Seed only an empty application dataset. Record completion in the same
transaction as the fixture inserts. Subsequent runs succeed without
writing, even if seeded records have since been edited or deleted. If the
database is already populated and has no completion record, refuse seeding
and preserve its contents. A failed initial load rolls back entirely.

## Technical decisions

Use four distinct PostgreSQL logins. The bootstrap administrator provisions
the database and logins. The non-superuser migrator owns the application
schema and runs Goose. The application login serves HTTP requests. The demo
seeder uses a separate restricted login for fixture operations. Neither
the application nor the seeder inherits the migration or administrator role.

Place Greddit tables and Goose migration history in the dedicated
`greddit` schema. Set the search path for application, migration and seed
connections in PostgreSQL so that existing application SQL resolves
unqualified names in that schema. Update SchemaSpy and local instructions
to use the new schema.

Require distinct passwords for the four logins when provisioning a new
deployment. Supply the passwords through the local ignored environment
file or the deployment environment. The example file lists variables
without secret values. Pass only the credentials required for each
service's database connection, with the bootstrap administrator handling
role provisioning.

Use explicit table, sequence and operation grants. Give the app only the
permissions required by HTTP workflows. Use seed-specific inserts where
sharing application queries would require update or delete permissions.
Expose dataset emptiness to the seeder without giving it read access to
credentials or session data. Keep migration history and the seed
completion record outside the web application's grants.

[OWASP Database Security Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Database_Security_Cheat_Sheet.html)
and [PostgreSQL privileges](https://www.postgresql.org/docs/17/ddl-priv.html)
describe the underlying privilege model.

## Acceptance criteria

- DB-01. A fresh database can be initialized, migrated and seeded with
  the respective logins. The server completes supported operations using
  the restricted application login.
- DB-02. The runtime login cannot perform DDL, administer roles or modify migration history.
- DB-03. The seed login supports repeatable local fixtures and has
  independent grants. Both restricted logins lack schema ownership. Seed
  has no update or delete privileges.
- DB-04. Application tables and Goose migration history reside in
  `greddit`. The client logins resolve existing queries in that schema.
- DB-05. Deployment credentials are supplied per role and absent from
  tracked configuration and application diagnostics.
- SEED-01. The first run loads fixtures atomically. Reruns after application
  edits and deletions leave rows untouched. A populated unseeded database
  is preserved and the seed command reports refusal.
- AUTHZ-01. Author-only actions preserve account isolation and database integrity.

## Verification strategy

- DB-01. Start from a disposable empty PostgreSQL volume. Verify bootstrap,
  migration, seeding and application startup in order. Run HTTP operations
  using the restricted application credentials.
- DB-02. Inspect effective privileges in a disposable PostgreSQL instance and check denial of schema and role administration under the runtime login.
- DB-03. Run the seeder twice under the seed login, then sign in using the
  application login. Inspect both roles' independent grants and verify
  that seed cannot update or delete rows.
- DB-04. Inspect schema and object ownership, role search paths and
  migration history in a disposable database. Verify the SchemaSpy target.
- DB-05. Exercise deployment configuration with disposable credentials.
  Inspect service environment keys and failure output without printing
  credential values.
- SEED-01. Modify and delete fixtures using the application, run the
  seeder again and compare persisted state. Run against a second,
  pre-populated unseeded database and check refusal. Exercise a failed
  initial load and check that fixture rows and the completion record roll
  back together.
- AUTHZ-01. Exercise ownership and account isolation through HTTP using two accounts. Check persisted state after a rejected operation.
