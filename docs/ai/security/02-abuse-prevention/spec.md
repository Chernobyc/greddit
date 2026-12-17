# Abuse prevention and resource protection

Approved on 2026-12-17.

## Context

Greddit limits the size of authentication forms and the time to read HTTP
headers. It currently has no attempt throttling on sign-in or recovery.

## Goals

Limit repeated authentication attempts and bound resource use in the
single-instance deployment.

## Non-goals

Distributed counters and persistence of limits across process restarts are
outside this cycle.

## Requirements

Store throttling state in application memory. Keep separate limits for
sign-in and recovery, each by submitted account identifier and by request
source. Apply the same throttling rules to existing and unknown usernames.
Bound the number of tracked entries and reclaim expired state.

For each authentication operation, allow up to five failed attempts per
submitted username and up to 30 requests per source IP per 15-minute window.
Treat these as initial deployment values. Reject excess requests with HTTP
429. Use a generic response that does not identify which limit was reached.

Apply the following initial budgets to registration and signed-in actions.

| Action | Key | Budget |
| --- | --- | --- |
| Registration | Source IP | 5 requests per 15 minutes |
| Community creation | Account ID | 5 requests per hour |
| Post creation and editing | Account ID | 10 requests combined per 15 minutes |
| Comment creation and editing | Account ID | 30 requests combined per 15 minutes |
| Voting, subscribing and unsubscribing | Account ID | 60 requests combined per minute |

Use the stable account ID across sessions and username changes. Keep
content deletion available after the corresponding create and edit budget
is exhausted.

Use the following initial server deadlines.

| Scope | Timeout |
| --- | --- |
| HTTP request headers | 5 seconds |
| Entire HTTP request read | 15 seconds |
| HTTP response write | 20 seconds |
| Idle keep-alive connection | 60 seconds |
| Application handler after header read | 15 seconds |
| Database operation, including pool acquisition | 5 seconds, bounded by the handler deadline |

Propagate cancellation from the request to database work.

Use the following initial capacity settings.

| Resource | Limit |
| --- | --- |
| HTTP request headers | 32 KiB through the Go server's header limit |
| Request body | 128 KiB globally, with existing lower form limits applied |
| Concurrent Argon2id work | 4 active operations per server process |
| PostgreSQL connections | 12 per server process |

Reject Argon2id work at capacity with HTTP 503. Keep the reservation until
the computation finishes, including when its request is canceled. Reuse
the authentication mutation's transaction budget for database work that
must commit atomically.

## Technical decisions

The maintainer selected in-process counters. Each running instance has
its own counters, which reset when it restarts. Account and source limits
follow the guidance on authentication throttling in
[NIST SP 800-63B-4](https://pages.nist.gov/800-63-4/sp800-63b.html#rate-limiting)
and the [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html#login-throttling).

Send `Retry-After` on HTTP 429 as a whole number
of seconds. Use the longest active wait, rounded up to the nearest minute.
The response carries no per-account counters. A rejected request does not
restart the active wait window. [RFC 6585 §4](https://www.rfc-editor.org/rfc/rfc6585.html#section-4)

In the direct deployment, use the socket peer
address. For a future single reverse proxy, support an explicit allowlist
of proxy addresses or CIDRs. Accept its single `X-Real-IP` value only
when the socket peer is in that allowlist and the value is a valid IP
address. The proxy must overwrite the header on each upstream request.
Use the peer address when the setting is empty or the supplied address
is missing or invalid. Keep this setting independent of the cookie
transport configuration. This preserves per-client limits when proxying
and keeps direct deployments independent of forwarding headers.

## Acceptance criteria

- LIMIT-01. Active limits are enforced across concurrent requests to the same process, with independent policies for sign-in and recovery.
- LIMIT-02. Counter storage stays bounded and expired entries are reclaimed.
- LIMIT-03. A limited response is HTTP 429 and carries a generic message and a valid retry delay.
- LIMIT-04. Registration and signed-in actions follow their respective budgets. A different session or username for the same account shares its budget. Post and comment deletion remain available after their write budgets are exhausted.
- TIME-01. The server applies the agreed transport deadlines. Handler cancellation bounds database operations and pool acquisition.
- CAP-01. Oversized headers and bodies are rejected at the configured limits. Smaller route limits still apply.
- CAP-02. At most four HTTP password hash operations run concurrently. Excess work receives 503, and canceled requests release their reservations when computation finishes.
- CAP-03. The server configures a pool of at most 12 PostgreSQL connections.
- IP-01. Source IP selection follows the approved proxy trust policy.

## Verification strategy

- LIMIT-01. Submit parallel requests under the same account and source keys. Verify only the allowed number proceeds and that an unrelated key retains its own budget.
- LIMIT-02. Exercise the configured capacity with distinct keys and use a controlled clock to verify expiration and reclamation.
- LIMIT-03. Compare limited responses for existing and unknown usernames under identical request histories. Verify the delay for one active limit and for both limits, and check that another rejected request does not extend the window.
- LIMIT-04. Check each group at its threshold and on the next request, across accounts, sessions and username changes. Exercise normal forms and HTMX actions, and verify that an author can still delete their own content.
- TIME-01. Verify server settings and exercise slow reads, handler cancellation and operations waiting for a database connection. Use shorter test deadlines to keep the suite deterministic.
- CAP-01. Exercise the header limit through a real HTTP listener. Send oversized bodies with known and streamed lengths and exercise an existing smaller form limit.
- CAP-02. Hold four hashing slots in a controlled test, attempt a fifth operation, and verify recovery after release, including a canceled request.
- CAP-03. Inspect the constructed server pool configuration and exercise a wait against a saturated pool.
- IP-01. Compare direct requests with forwarding headers, valid forwarded addresses from an allowed proxy, and invalid or repeated values.
