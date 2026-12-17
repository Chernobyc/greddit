# Error handling and security monitoring

## Context

Echo records the method, route template, status and duration. The server
writes text logs to stderr. There is no request identifier or consistent
record of security decisions. Cross origin rejection can occur before
Echo, and a login failure can render a normal form response, so access
logs alone do not describe these outcomes.

## Goals

Give users useful errors without disclosing internals. Give maintainers
structured, correlated evidence to investigate failures and security events.

## Non-goals

External collectors, alert delivery, dashboards, changes to access policies
and review of reported vulnerabilities are outside this cycle.

## Requirements

Generate a server controlled request identifier and return it in
`X-Request-ID`. Include it in application records for the request,
including early cross origin denials. Use a generic, user facing message
for unexpected server failures. Preserve existing contextual form messages,
HTTP status codes, protocol headers including `Retry-After`, and normal
browser and HTMX flows.

Record authentication and recovery outcomes, successful credential and
account changes, sign out, authorisation denials, CSRF and cross origin
denials, and rate limit decisions. Treat ordinary missing sessions and
routine form validation as normal traffic. Emit security events where the
decision is made and report successful mutations only after they succeed.
Use stable event names, outcome and reason codes, route templates where
available, and a known account ID where relevant. Omit IP addresses,
submitted usernames, raw URLs, query strings, form bodies, credentials,
tokens and cookies. Classify internal failures using safe diagnostic fields
such as operation names and database error codes. Exclude raw error and
panic text, SQL, database connection strings and SQL parameters.

Write JSON records to stderr and additionally write security events and
internal error diagnostics to a searchable plain text file. Store that file
in a private log directory outside the container filesystem so the operator
can open it directly and keep it across container replacement. Use bounded
rotation for both outputs. Document how to copy relevant rotated files or
selected records to a restricted archive before rotation removes them.
Report a file output failure to stderr without exposing sensitive data or
interrupting request handling. Document event ownership, access control,
retention and manual checks for repeated denials and bursts of failures.

## Technical decisions

Use the existing slog pipeline with JSON output to stderr and a second text
output for security history and diagnostics. Inspect the file directly with
an editor or a text search tool. Saving selected records in an operator
archive keeps them beyond the local rotation window. A single JSON output
would simplify storage and collection but require using Docker log access
and reading the structured output. Both outputs use the same allowlisted
fields and request ID.

Centralise unexpected HTTP errors at the app boundary. Per handler
responses allow individual wording but make coverage of panic and middleware
paths harder to verify. Keep expected form feedback at the existing handlers.

Use account IDs only when already known and correlate unknown or anonymous
actions by route, outcome and time. Source addresses or pseudonyms could
improve source correlation but add privacy and retention requirements.

References: [OWASP ASVS 5.0 V16](https://github.com/OWASP/ASVS/blob/v5.0.0/5.0/en/0x25-V16-Security-Logging-and-Error-Handling.md),
[Logging Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html)
and [Error Handling Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Error_Handling_Cheat_Sheet.html).

## Acceptance criteria

- ERR-01. Unexpected handler failures and panics return a generic response
  and a request identifier. Each failure produces one sanitised diagnostic.
- ERR-02. Expected denials and validation retain their status, safe feedback,
  required headers and browser or HTMX behaviour.
- LOG-01. Access, security and error records are valid JSON, with a matching
  server generated ID for a request. A supplied request ID is ignored.
- LOG-02. The listed security decisions produce events with a stable schema.
  Logs and error responses exclude sensitive values.
- OPS-01. The operator can open and search the text log on the host. A
  recreated container preserves existing records, rotation bounds both
  outputs, and selected records can be archived. Documentation includes
  manual monitoring examples and retention and access instructions.

## Verification strategy

- ERR-01 and LOG-01. Inject a handler failure and a panic through the app
  boundary. Compare the response ID with captured logs and count diagnostics.
- ERR-02. Exercise browser and HTMX errors, rate limits, and existing HTTP
  integration coverage. Check headers and presented feedback.
- LOG-02. Exercise successful and rejected security flows, including
  rejection before Echo. Insert dummy sensitive data into controlled test
  inputs and failures and confirm it is absent from responses and logs.
- OPS-01. Inspect resolved Compose logging configuration without exposing
  credentials. Generate and search text records, recreate an isolated
  container, force rotation with a small limit, and test a failed file write
  with JSON output still available. Reproduce the archive and monitoring
  instructions against local test logs.
