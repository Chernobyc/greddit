# Authorization and database security implementation plan

Approved on 2026-12-17.

1. Record the approved role and database setup decisions in a new ADR.
   Bootstrap the four logins on an empty PostgreSQL volume and create the
   `greddit` schema with the migrator as owner. Configure role search paths,
   restrict schema creation and wire independent credentials through
   `compose.yaml` and `.env.example`. Exercise clean startup and inspect
   schema ownership and per-service credentials (DB-01, DB-04, DB-05).
2. Run Goose as the migrator and define explicit schema, table and
   sequence grants. Give the HTTP and seed processes no role membership or
   migration history access. Set up SchemaSpy for the dedicated schema.
   Verify positive and negative permissions with separate database
   connections (DB-01 through DB-04).
3. Add a seed completion record and a narrow read path for checking
   population. Update `cmd/seed` and `queries/seed.sql` to load only an
   empty dataset and mark successful completion atomically. Keep the
   transaction lock for simultaneous seed invocations. Replace shared
   updates with fixture inserts and let unexpected conflicts abort the
   transaction. Verify no-write reruns after edits and deletes, refusal on
   a populated unseeded dataset and rollback on failure (DB-03, SEED-01).
4. Run the HTTP integration suite against the restricted app login in a
   disposable PostgreSQL instance. Give test fixture setup a privileged
   connection separate from the application handler. Recheck author-only
   post and comment updates and deletes, private subscriptions, votes and
   integrity checks (AUTHZ-01).
5. Update `Taskfile.yml` and `README.md` for direct Go development,
   migration and seeding credentials, Compose startup and the clean-volume
   rollout. Verify generated SQL, lint, build and the complete integration
   job using its CI container network settings. Exercise a clean Compose
   demo and record results.

## Risks and recovery

- Start the initial demo seeding before the HTTP server. Run manual initial
  seeding with the application stopped. Keep fixture insertion and the
  completion record in the same transaction.
- Use only disposable test volumes for teardown and restart verification.
  Document the maintainer's local volume reset as a rollout operation.
- Audit query permissions against the actual statements, including identity
  sequences, foreign keys, row locks and returned columns.
- Keep secrets out of command output, tracked files and verification logs.
  Preserve project tooling commands when no database credentials are set.
