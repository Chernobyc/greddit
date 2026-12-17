# Error handling and security monitoring verification

Verified locally on 2026-12-17.

| Criteria | Command or check | Result | Evidence |
| --- | --- | --- | --- |
| All | `docker compose run --build --rm tools task check test build` | Verified | Formatting and generated outputs matched, lint reported `0 issues.`, unit tests completed and the server built. |
| ERR-01, LOG-01 | `TestUnexpectedHTTPFailures`, `TestCrossOriginDenialHasRequestID` | Verified | Database errors and panics produced one sanitised diagnostic with the response request ID. The tests checked preservation of a previously committed response and correlation for a denial before routing. |
| ERR-02, LOG-02 | `task test:integration` | Verified | The PostgreSQL suite passed in 38.689 seconds. It checked form feedback, retry headers and security events for authentication, recovery, account changes, authorisation, limits and CSRF. Sample account secrets and submitted usernames were absent from the log. |
| ERR-02 | Brave in headless mode against an isolated Compose demo | Verified | `HTTP: validation feedback, ordinary forms, HTMX and HTMX outage notice passed.` The notice was triggered by stopping the disposable PostgreSQL instance. |
| OPS-01 | `TestTextLogRetainsAndRotatesSecurityHistory`, `TestTextLogFailurePreservesJSON` | Verified | The text file rotated at a small test limit. A missing log directory produced one degradation warning and both events remained available in JSON. |
| OPS-01 | Isolated Compose demo and documented `jq` query | Verified | The manual query found one denied login. The text log contained an unexpected request error and preserved its contents after the app container was recreated. The configured Docker log limit was inspected. |
| All | Maintainer CI | Pending | Local checks complete. |

An initial host run was blocked by the build cache and loopback restrictions.
The first tool container check flagged three temporary file reads in the
rotation test. After switching those reads to `os.Root`, verification was
repeated using the tools container and local disposable PostgreSQL instances.
The isolated Compose test removed its own containers and database volume.
