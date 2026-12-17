# Authorization and database security verification

Verified locally on 2026-12-17.

| Check | Result |
| --- | --- |
| `task fmt:check generate:check` and `sh -n scripts/init-db.sh` | Passed. Generated sqlc and templ output matched. |
| Focused Go unit tests for the seeder and internal packages | Passed. |
| `task test:integration` on the host | Passed in 39.184 seconds with disposable PostgreSQL 17.9 containers and separate roles. |
| Clean Compose demo on an isolated project and volume | Passed. The stack built, applied Goose migrations as the migrator, seeded and served a demo community through the app login. |
| Host `task migrate` and `task seed` against the isolated Compose database | Passed after switching the Task commands to shell environment expansion. The repeated seed reported prior completion. |
| CI run | Pending maintainer verification. |

| Criteria | Evidence |
| --- | --- |
| DB-01, DB-04 | Clean Compose startup and integration setup both provisioned the four logins on fresh PostgreSQL databases. Restricted connections resolved the `greddit` schema, and Goose history belonged to the migrator. The SchemaSpy configuration targets `greddit`. |
| DB-02, DB-03 | The integration checks rejected schema changes, role creation and migration history reads for both restricted logins. The seed login also received privilege errors for fixture updates and deletes and for credential and session reads. |
| DB-05 | The isolated Compose configuration was checked in memory. Application, migration and seed services received only their own database credentials. The example environment file contains empty password settings. |
| SEED-01 | Tests sign in after initial seeding, rename a seeded account, delete a post and confirm that the next seed does not recreate either record. A populated unseeded database is preserved. An injected check constraint failure rolls back the initial inserts and leaves the completion record absent. |
| AUTHZ-01 | The HTTP integration suite runs under the restricted app login. Existing tests cover author-only mutations, account-scoped subscriptions and votes, and comment parent constraints. |

The Compose smoke test removed its disposable volume. SchemaSpy's selected
schema was checked in Compose configuration.
