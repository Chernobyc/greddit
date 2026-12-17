# ADR 0002 — Account security

**Status** — Accepted

## Context

The local demo needs long Unicode passwords, session management and an account
lifecycle. The maintainer accepts recreating demo data when upgrading.

## Decision

Use Argon2id with 19 MiB, two passes and parallelism one. Accept passwords
of 15 through 128 Unicode code points and store only salted hashes.
Issue a single-use recovery code at registration and after recovery.
Require a separate sign-in after registration and recovery.

Expire sessions after 25 hours of inactivity or seven days after sign-in.
Support individual and account-wide sign-out. Replace sessions atomically
with credential changes. Reserve historical usernames and detach retained
public content from deleted accounts.

Configure the session cookie's Secure flag at startup. The loopback demo
uses HTTP and an HTTPS frontend can enable Secure cookies through configuration.

This updates the authentication and session portions of ADR 0001.
See the [acceptance criteria](../ai/security/01-authentication/spec.md).
