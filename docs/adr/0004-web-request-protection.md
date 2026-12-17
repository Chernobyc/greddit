# ADR 0004 — Web request protection

**Status** — Accepted

## Context

Greddit serves browser forms and HTMX fragments on the same origin. The
existing origin and cookie protections can be supplemented at the form and
response boundaries.

## Decision

Require server-signed HMAC tokens on state-changing forms. Bind tokens to
the active session or a short-lived guest cookie. Generate a local signing
key at startup or load one from deployment configuration. Keep Go's
CrossOriginProtection in place.

Validate form shape before invoking mutations. Validate URL identifiers
before resource lookups. Keep user content as plain text in templ views.

Enforce a same-origin Content Security Policy with restricted HTMX
settings. Apply common security headers centrally and prevent caching of
token-bearing and personalized responses. HSTS belongs to the HTTPS
frontend during deployment.

See the [specification](../ai/security/03-web-security/spec.md) for
accepted request behavior and verification criteria.
