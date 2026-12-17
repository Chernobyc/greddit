# Abuse prevention and resource protection implementation plan

Approved on 2026-12-17.

1. Record approved throttling, timeout and source IP decisions in an ADR. Add a bounded, concurrency-safe in-process limiter with an injectable clock for tests. Reserve an attempt before verification so concurrent requests share the same budget. Release successful reservations and exclude internal failures from the failed-credential count. Test expiration, capacity, parallel requests and retry calculations (LIMIT-01 through LIMIT-03).
2. Wire IP extraction and route budgets through `internal/config`, `internal/app`, `internal/auth` and the content handlers. Apply IP-based registration, sign-in and recovery limits before expensive work. Apply signed-in budgets using the session account ID. Return a common 429 response with a rounded retry delay. Verify normal form and HTMX flows, account isolation and the direct and proxy IP rules (LIMIT-01, LIMIT-03, LIMIT-04, IP-01).
3. Bound hash work in `internal/auth`. Share admission across HTTP flows that hash or verify passwords, including the fallback credential check. Return 503 on saturation and preserve the slot until the work completes. Test concurrency and canceled requests (CAP-02).
4. Configure the HTTP server and PostgreSQL pool in `cmd/server` and place the handler deadline and global body cap at the application boundary. Apply the database budget to application queries and transactions, including connection acquisition. Preserve shorter route body limits. Exercise the actual listener and the cancellation paths (TIME-01, CAP-01, CAP-03).
5. Document initial values and the optional proxy trust setting in the deployment instructions. Run format, lint, build and integration checks. Record acceptance results and exercise browser form and HTMX behavior where affected.

## Risks and recovery

- Counter state resets on process restart and belongs to one instance.
- Use a finite admission budget for counter entries and reclaim expired
  entries without evicting active limits.
- Reject excess hash work before it can create an unbounded wait queue.
- Deployments behind a reverse proxy must overwrite the configured header
  and limit backend access to the intended peers before enabling trust.
- Test tighter limits using controlled fixtures and preserve deletion paths
  for signed-in authors.
