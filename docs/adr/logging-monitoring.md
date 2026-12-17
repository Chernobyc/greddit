# Error handling and security monitoring

**Status** — Accepted

- **Unexpected failures.** Use a central HTTP error handler with a safe
  response and a server generated request ID. Keep expected form feedback
  at its source, where it can identify the field or action to correct.
- **Event output.** Record decisions at the relevant checks. Send JSON to
  stderr and retain a readable text history of security decisions and
  request errors. Stderr supports collection and continues to work during
  database or text file outages. An audit table would couple logging to the
  database and require separate administration and access controls.
- **Recorded data.** Use route templates, action and reason codes, and
  authenticated account IDs where available. Omitting raw inputs and network
  identifiers limits the data that must be protected. It also limits
  correlation of anonymous requests to time and event patterns.
- **Retention.** Rotate local output and store the text history on the host.
  Keep selected records through operator managed archives. Use manual
  queries during this cycle and leave alert delivery to deployment tooling.

See the [specification](../ai/security/05-logging-monitoring/spec.md)
and [operator guide](../operations/security-logs.md).
