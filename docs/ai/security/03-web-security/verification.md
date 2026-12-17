# Web application security verification

Verified on 2026-12-17.

| Check | Result |
| --- | --- |
| `docker compose run --build --rm tools task generate` | Passed. Generated templ output matched the working tree. |
| `docker compose run --build --rm tools task check test build` | Passed. Formatting, generated output, lint, Go tests and server build. |
| `docker run --rm --network host -e TESTCONTAINERS_HOST_OVERRIDE=localhost -v /var/run/docker.sock:/var/run/docker.sock greddit-tools task test:integration` | Passed in 30.381 seconds using the GitHub Actions container network settings. |
| Headless Brave against the application handler and disposable PostgreSQL | Passed ordinary registration, sign-in, community creation, post creation, sign-out and recovery. Repeated vote and subscription swaps passed with enforced CSP on HTTP and test HTTPS. No CSP violations were observed in the exercised flows. |

| Criteria | Evidence |
| --- | --- |
| CSRF-01 | Integration coverage checks that all 19 POST routes reject requests without a token in the appropriate session context. Existing origin protection rejects a request carrying a valid token from a cross-origin browser context. |
| CSRF-02–03 | Unit tests exercise malformed, tampered, expired and mismatched tokens, plus verification with a configured key after restart. Integration checks cover guest-cookie attributes, transitions to signed-in sessions and rejection after session rotation. Browser forms and consecutive HTMX swaps carry their issued tokens. |
| CSP-01, HEAD-01 | Browser flows use the enforced policy in both test profiles. Integration tests assert response headers on normal, early rejection and error responses. Guest forms and refreshed HTMX fragments carry no-store. |
| OUT-01 | Integration tests exercise text and attribute escaping in posts, comments, community descriptions and validation re-renders. Fragment tests verify origin-relative actions. |
| IN-01–03 | Integration tests exercise duplicate fields, unknown fields, query-only tokens, malformed encoding, unsupported media types and existing size limits. Feed parameters and path formats are checked alongside the existing content and account constraints. |

HTTPS was exercised against a local test endpoint with a test certificate.
HSTS and external proxy configuration remain deployment checks.
