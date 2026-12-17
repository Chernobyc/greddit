# Authentication and account security verification

Verified on 2026-12-17.

| Check | Result |
| --- | --- |
| `docker compose run --build --rm tools task generate` | Passed. Generated output matched the working tree. |
| `docker compose run --build --rm tools task check test build` | Passed. Includes line endings, formatting, generated output, lint, Go tests and server build. |
| `task test:integration` | Passed against disposable PostgreSQL 17.9 containers in 19.542 seconds. |
| Headless Brave against the application HTTP handler and a disposable PostgreSQL database | Passed registration and code display, sign-in, username change, sign-out on all devices, account recovery and deletion using browser forms. |
| `go test ./internal/auth -run '^$' -bench BenchmarkVerifyPassword -benchtime=5x` | Passed. Mean verification time was 19.48 ms over five iterations on an AMD Ryzen 7 5700G. |

| Criteria | Evidence |
| --- | --- |
| PW-01–PW-04 | Password boundary tests, multibyte passphrase verification, independent salts, profile inspection, double seeding and demo account sign-in. |
| PW-05 | Invalid current password, credential change, replacement session and rejection of the old credentials and both prior sessions. |
| AUTH-01–02 | Registration produces a non-cacheable recovery-code page with no session cookie. Username change updates public attribution and reserves the retired name. |
| REC-01 | Two concurrent resets using one code yield one success. The previous session is rejected and the replacement code can be used. |
| SESS-01–02 | Idle refresh and expiration, absolute expiration, account-wide revocation and isolation of a second account. |
| DEL-01 | Incorrect confirmation rejected. Deleted profile status, name reservation, code and session invalidation, retained community, post and comments. |
| HTTPS-01 | Local HTTP, a Go TLS server with a cookie jar, relative redirects and a simulated HTTP backend request behind an HTTPS frontend. |

The browser check covered the local HTTP deployment. HTTPS was exercised by
the integration suite. Production TLS termination and rollout configuration
remain deployment verification items.
