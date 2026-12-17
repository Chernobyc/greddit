# Abuse prevention and resource protection verification

Verified on 2026-12-17.

| Check | Result |
| --- | --- |
| Container tasks `generate`, `check`, `test` and `build` | Passed. Generated files matched and golangci-lint reported zero issues. |
| Go integration suite with a temporary browser test overlay | Passed against disposable PostgreSQL 17.9 containers. |
| Headless Brave against the application HTTP handler | Passed ordinary sign-in throttling and visible HTMX feedback after the vote budget was exhausted. |
| Local Go race detector for the limiter and HTTP packages | Blocked. This environment has no C compiler for cgo. The standard concurrency tests passed. |

| Criteria | Evidence |
| --- | --- |
| LIMIT-01–02 | Parallel reservations share the same budget. An independent key retains its own budget. Capacity rejection, expiration and late release are tested with a controlled clock. |
| LIMIT-03 | Existing and unknown usernames receive the same limited status and retry metadata under equivalent account histories. The tests exercise separate sign-in and recovery counters and a source-wide limit. |
| LIMIT-04 | PostgreSQL integration tests exercise registration, community creation, post and comment writes, votes and subscriptions. A second session and a username change share the account budget. Deleting content still works after write budgets are spent. |
| TIME-01 | A real HTTP listener rejects slow incomplete headers. A canceled handler returns 503 and a blocked pool acquisition respects the request deadline. |
| CAP-01 | A real listener rejects oversized headers. Application tests reject oversized declared and streamed bodies at the global limit. The registration route still rejects bodies over its smaller limit. |
| CAP-02–03 | A fifth password operation receives 503 while four reservations are held. Capacity returns after release. The server pool configuration caps PostgreSQL connections at 12. |
| IP-01 | Unit tests cover direct and trusted peers, single valid forwarded addresses, missing and malformed addresses, repeated headers and IPv6 normalization. |

The original pagination fixture exceeded the new per-account post budget. It
now loads pagination data directly and the separate write-budget integration
test covers the limit. Proxy header handling was verified at the application
boundary. An external proxy deployment remains a rollout check.
