# ADR 0005 — PostgreSQL roles and demo seeding

**Status** — Accepted

## Context

The local stack previously used the administrator credentials for Goose,
demo seeding and the web process. Demo data can be recreated on a fresh
volume. User changes made after initial loading should be preserved.

## Decision

Use independent administrator, migrator, app and seed logins. Bootstrap a
fresh database using distinct environment-backed passwords. The migrator
owns the `greddit` schema and Goose history. Application and seed logins
receive explicit privileges for their queries. The seed login writes
fixtures and the completion record through inserts.

Load an empty demo database in one transaction. Record completion in that
transaction and stop on subsequent runs without modifying the dataset.
Refuse to load a populated database without a completion record.

See the [specification](../ai/security/04-authorization-database/spec.md)
for the scope and verification criteria.
