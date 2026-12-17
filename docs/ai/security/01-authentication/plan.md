# Authentication and account security implementation plan

Approved on 2026-12-17.

1. Record the approved account and session decisions in a new ADR and update the status of ADR 0001 to identify the partial replacement of its password-storage decision. Map the decisions to PW-01 through PW-05, AUTH-01/02, REC-01, SESS-01/02 and DEL-01.
2. Extend migrations and sqlc queries for credentials, name reservations, session activity and account deletion. Make author and creator references nullable and adapt content reads to retain rows with deleted authors. Distinguish renamed and deleted profile names. Serialize competing changes to a user's credentials and sessions and enforce name uniqueness across registration and rename. Regenerate sqlc and check schema creation on a fresh test database.
3. Implement password validation, Argon2id storage and verification in the auth package. Share password handling with the demo seeder, update demo credentials and README instructions, and verify registration and repeat seeding (PW-01 through PW-04, AUTH-01).
4. Implement server-side session deadlines and both sign-out actions in the session queries, auth service and handlers. Verify boundary timestamps and account isolation (SESS-01/02). Recheck credentials or their version before committing a login racing with password changes, recovery or deletion.
5. Add password change, username change and one-time recovery in the auth service and forms. Commit credential and session changes together. Verify rejected requests, concurrent recovery, retired names and access from existing browsers (PW-05, AUTH-02, REC-01).
6. Implement confirmed deletion and anonymous attribution across account, community, post and comment handlers and templates. Preserve ownership checks for surviving content. Regenerate templates and verify DEL-01 with multiple authors and nested replies.
7. Cover HTTPS-01 in the ADR. Parse SESSION_COOKIE_SECURE in internal/config, pass it through cmd/server and internal/app to the shared cookie constructor in internal/auth, and use that policy for every session cookie. Expose the option through compose.yaml and document it in .env.example and README, including the requirement for an HTTPS frontend when enabled. Keep links and redirects origin-relative. Test both transport profiles and an upstream TLS termination scenario.
8. Update unit and integration tests and run the project's format, generated-file, unit and PostgreSQL integration checks. Record the outcome for each specification criterion and measure password verification latency. Verify the complete demo on a disposable database before handing the cycle to the maintainer for commit.

## Risks and recovery

The password format change requires recreating legacy demo data or restoring the previous application together with its database. Use disposable fixtures for migration and deletion checks. A failed account mutation must roll back in full. Explicitly exercise public reads after deletion because an inner join on the departed author would hide retained content.
