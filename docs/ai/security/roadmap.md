# Greddit security hardening

The six cycles share the `feat/security` branch and one final pull request.
Each cycle has its own `spec.md` and `plan.md` in the directory listed below.

| Cycle | Directory | Scope | Status |
| --- | --- | --- | --- |
| 1 | `01-authentication/` | Authentication, password policy and storage, sessions, cookies, account changes, recovery, deletion and content ownership after deletion | Implemented, verified and committed |
| 2 | `02-abuse-prevention/` | Login throttling, abuse prevention, timeouts and resource limits | Implemented, verified and committed |
| 3 | `03-web-security/` | CSRF and XSS defenses, response headers, HTMX and input validation | Implemented, verified and committed |
| 4 | `04-authorization-database/` | Access control, ownership checks, database privileges, data integrity and secrets | Implemented, verified locally and committed |
| 5 | `05-logging-monitoring/` | Error disclosure, security events, log protection and monitoring | Implemented, verified locally and committed. CI pending. |
| 6 | `06-security-review/` | Review reported issues, track remediation and verify regression coverage | Pending |

## Cycle workflow

1. Review the current implementation and prior cycle results. Discuss requirements and alternatives with the maintainer.
2. Save the specification and plan. Obtain confirmation of the specification and explicit approval of the plan before implementation.
3. Implement the approved changes. Record new architectural decisions in an ADR. Return to planning if scope or approach changes.
4. Verify the changes against the acceptance criteria. Record results, including failed or blocked checks, for the final report.
5. The maintainer stages and commits the cycle. Update progress before moving to the next cycle.

## Review and delivery

The maintainer reported at least three potential issues affecting signed-out users.
Their number and impact remain unverified. In cycle 6, record the available
evidence, disposition, corrective changes and regression results for each report.

After cycle 6, run cross-cycle verification and consolidate all results into one
session report and one local PR draft. The maintainer opens the pull request.

## References

- [Greddit architecture and distribution](../../adr/0001-architecture-and-distribution.md)
- [OWASP ASVS 5.0.0](https://github.com/OWASP/ASVS/releases/tag/v5.0.0)
- [OWASP Cheat Sheet Series](https://cheatsheetseries.owasp.org/IndexASVS.html)
- [NIST SP 800-63B-4](https://pages.nist.gov/800-63-4/sp800-63b.html)
