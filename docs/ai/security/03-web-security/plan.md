# Web application security implementation plan

Approved on 2026-12-17.

1. Record approved browser security decisions in a new ADR. Add a CSRF
   signer and verifier under `internal/webhttp`. Wire the key through
   `internal/config`, `cmd/server` and `internal/app`. Bind tokens to the
   active session or the expiring guest cookie. Test tampering, mismatched
   bindings, expiration, session rotation and key configuration
   (CSRF-01 through CSRF-03).
2. Share bounded form decoding and token verification in `internal/webhttp`.
   Apply them to the POST routes in `internal/auth`, `internal/communities`,
   `internal/posts` and `internal/comments` after body limits and before
   mutations. Keep the origin check in `internal/app`. Render a shared hidden
   input in all changing forms, including HTMX fragments. Update integration
   clients to use tokens issued by the server (CSRF-01 through CSRF-03, IN-01).
3. Validate recognized path and query values before resource access. Retain
   service rules and field feedback. Check templates and HTMX attributes for
   context-aware escaping and origin-relative destinations. Add regression
   cases in `tests/integration` (IN-02, IN-03, OUT-01).
4. Apply common headers at the outer HTTP boundary and no-store when
   rendering sensitive pages and fragments. Configure HTMX from the shared
   layout and keep JavaScript and styles in local assets. Document CSP,
   proxy responsibilities for HSTS and signing-key configuration in
   `README.md`, `.env.example` and Compose (CSP-01, HEAD-01).
5. Regenerate templ output using the project's tools container. Run format,
   lint, build and integration checks. Run the integration job using the
   GitHub Actions container network configuration. Exercise normal and HTMX
   forms in a browser with CSP enforcement under HTTP and test HTTPS.
   Record results by criterion for the final report.

## Risks and recovery

- Pair the HTML form changes and verification in one rollout so legitimate
  forms include the required token. Reload stale forms after a restart
  when the server uses an ephemeral key.
- Preserve request-body caps when parsing for CSRF. Ensure rejected
  requests do not reach mutating handlers.
- Check the browser for CSP violations, especially after HTMX swaps and
  during error feedback. Fix asset configuration if supported flows break.
