# Web application security

Approved on 2026-12-17.

## Context

Greddit wraps its HTTP handler with Go's CrossOriginProtection and sets
SameSite=Lax on its session cookie. The application registers 19 POST
routes that change state. Eight belong to registration, sign-in, recovery
and account settings. The remaining routes change communities,
subscriptions, posts, comments or votes. The existing integration tests
exercise origin protection for sign-in, sign-out and post voting.

## Goals

Apply consistent CSRF protection to ordinary forms and HTMX actions.
Review contextual output encoding, HTTP security headers and field
validation in this cycle.

## Non-goals

New browser-facing API capabilities and changes to account authorization
are outside this cycle.

## Requirements

Attach a token to every browser form that changes state. Signed-in tokens
are tied to the active session.
Guest tokens allow registration, sign-in and recovery before a session
exists. An invalid or missing token produces HTTP 403 before the action
changes application state. Ordinary forms and HTMX submit the token as a
hidden field. Protect the cookie used by guest forms with the configured
transport policy and keep tokens out of URLs and logs.

Enforce CSP for browser documents by default. Allow same-origin scripts,
styles and HTMX requests. Restrict form destinations to the same origin
and disallow framing, inline scripts and evaluation of strings as code.
Configure HTMX to use same-origin requests and disable eval, scripts in
fragments and automatic inline indicator styles. Verify the policy in a
browser before completing the cycle.

Set common response headers centrally, including on error responses.
Set `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY` and
`Referrer-Policy: strict-origin-when-cross-origin`. Disable camera,
microphone and geolocation through Permissions-Policy. Set
`Cache-Control: no-store` on responses carrying CSRF tokens, recovery
codes or personalized data. Public static assets can retain their own
cache policy. Configure HSTS at the HTTPS frontend during rollout.

Render user content as plain text with templ's context-aware escaping.
Construct link, form and HTMX destinations from validated route values and
application-defined path components. Apply these rules to full pages,
validation re-renders and HTMX fragments.

Validate input at the HTTP boundary and preserve semantic checks in services
and SQL. Parse POST forms as application/x-www-form-urlencoded and read
their fields from the body. Return 415 for an unsupported form media type.
Return 400 for malformed encoding, unknown POST fields or duplicate scalar
fields, including the CSRF field. Return 400 for malformed or duplicate
recognized query parameters such as page and sort. Ignore unknown query
parameters. Validate usernames, community slugs and positive resource IDs
in paths before resource lookups. Return 404 for invalid paths.

Preserve field-level feedback for invalid values where Greddit already
rerenders a form. Keep the agreed username, password and content limits,
and validate recovery codes, deletion confirmation, votes and parent
comment identifiers against their existing formats. Authorization and
parent-comment relationships remain service and database checks.

## Technical decisions

Greddit signs and verifies CSRF tokens on the server with HMAC and a
server-only key. Bind authenticated tokens to the active session and guest
tokens to the short-lived guest cookie. The browser echoes the hidden field,
and cookie handling follows normal browser rules. HTMX sends the same form
field. [OWASP CSRF Prevention Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html)

Generate a random HMAC key at process start
for the local single-instance demo. Support an optional deployment secret,
`CSRF_SIGNING_KEY`, for stable signing across restarts or replicas. Reject
invalid configured keys at startup. Guest tokens expire server-side after
30 minutes and use a host-only HttpOnly SameSite=Lax cookie with Secure
following the configured transport profile. An expired form can be
refreshed to obtain a replacement token. Preserve CrossOriginProtection
alongside token validation.

## Acceptance criteria

- CSRF-01. Every state-changing route enforces the agreed CSRF policy.
- CSRF-02. Ordinary forms and HTMX can submit valid tokens. The transition from guest to signed-in state issues tokens for the new session.
- CSRF-03. A modified token or a token bound to another guest or authenticated session is rejected.
- CSP-01. The enforced policy supports ordinary forms, voting and subscriptions with no CSP violations in the tested flows.
- HEAD-01. Common security headers cover normal and error responses. Sensitive pages and fragments return no-store.
- OUT-01. User text remains inert across the applicable text, attribute and form contexts. Generated action URLs remain on the application origin.
- IN-01. POST form contracts enforce body-only fields, encoding, content type and scalar cardinality.
- IN-02. Path and recognized query values are validated before resource access or mutation. Unknown query parameters leave otherwise valid links usable.
- IN-03. Existing field constraints and form feedback are preserved.

## Verification strategy

- CSRF-01. Inventory routes and check missing and mismatched tokens, cross-origin rejection and unchanged operation state after rejection.
- CSRF-02. Run guest and signed-in flows in an actual browser, including HTMX fragment replacement, then repeat against the HTTPS test profile.
- CSRF-03. Check verification at the application boundary with a modified token and with tokens from a separate guest or authenticated session.
- CSP-01. Check the enforced response header and watch for CSP violations in browser form, voting and subscription tests.
- HEAD-01. Inspect public, personalized, static and error responses, including an early origin rejection. Check cache controls for a recovery code and for a refreshed HTMX fragment containing a CSRF token.
- OUT-01. Extend escaping checks for posts, comments, community descriptions, input values and fragment rendering. Assert the resulting DOM structure and origin-relative action URLs.
- IN-01. Exercise normal and HTMX form submissions, duplicate and unknown fields, query-only form fields, malformed encoding, unsupported media types and the existing body caps.
- IN-02. Exercise invalid IDs, community slugs and usernames, malformed or repeated page and sort, and a valid URL carrying an unknown query parameter.
- IN-03. Check boundary values and expected form feedback for credentials, content, parent IDs, votes and deletion confirmation.
