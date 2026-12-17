# Error handling and security monitoring implementation plan

1. Define safe request metadata, add an outer request identifier and use
   JSON slog output in `cmd/server` and `internal/app`. Capture cross origin
   denials using the existing protection hook where available. Check
   correlation across normal, unmatched and denied requests (LOG-01).
2. Add central error handling and sanitised panic recovery in
   `internal/app`. Adjust `internal/auth` error propagation as needed to
   retain safe diagnostic context. Preserve existing status and header
   semantics and leave product validation messages at their sources.
   Verify injected failures and HTMX responses (ERR-01, ERR-02).
3. Instrument decisions in `internal/auth`, `internal/abuse`,
   `internal/webhttp`, and the author checks in `internal/posts` and
   `internal/comments`. Use a shared event schema and record one event for
   each decision. Verify event coverage and exclusions with captured logs
   (LOG-01, LOG-02).
4. Add a rotating text file sink for security events and internal errors
   near the server logger. Use a private, ignored host directory in
   `compose.yaml`, with a configurable destination for direct execution.
   Configure bounded Docker logging for JSON. Add README instructions
   and an operator guide for manual searches, retention and archiving.
   Record the approved design in a new ADR (OPS-01).
5. Run focused and existing local integration checks, inspect effective
   Compose settings without printing credentials, and record results.

## Risks and recovery

- Cover both the outer HTTP wrapper and framework handlers. If a response
  has already started, preserve it and log the failure without trying to
  send a second response.
- Avoid accidental disclosure through error chains, panic values and
  untrusted request fields. Use allowlisted metadata and assertions with
  dummy secrets.
- Preserve `Retry-After` and existing form and HTMX behaviour. Check those
  paths before accepting changes to the common error handler.
- Keep the host log directory writable by the app process and restricted
  to authorised operators. If the file cannot be written at runtime,
  report degraded logging via stderr and retain the JSON stream. Archive
  required records before they age out of the rotation window.
