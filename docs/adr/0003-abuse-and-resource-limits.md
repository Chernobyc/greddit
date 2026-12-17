# ADR 0003 — Abuse prevention and resource limits

**Status** — Accepted

## Context

Greddit runs as a single application process with PostgreSQL. Repeated
authentication and content requests need independent budgets, and resource
use must stay bounded during bursts and slow requests.

## Decision

Store expiring, capacity-limited rate counters in the application process.
Count authentication failures by submitted username and all authentication
requests by source IP. Share signed-in action limits across sessions using
the account ID. Return HTTP 429 with a generic message and a rounded
`Retry-After` delay.

Use the socket peer by default. Allow an explicitly trusted reverse proxy to
overwrite and supply one `X-Real-IP` value. Configure trust separately from
TLS and cookie transport settings.

Bound HTTP headers, bodies, reads, writes and handler duration. Bound
PostgreSQL connection count and operation duration. Admit at most four
concurrent HTTP password operations and return HTTP 503 at capacity.

The [specification](../ai/security/02-abuse-prevention/spec.md) records
the initial values and the associated checks.
