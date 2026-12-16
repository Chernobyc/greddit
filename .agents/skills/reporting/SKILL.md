---
name: reporting
description: Close a Greddit improvement session or prepare requested session records, transcript or PR draft from existing work.
---

# Prepare the handoff

For a standalone request, prepare only the requested records. At the end
of an improvement, use the session name from `docs/ai/<session>/spec.md`.
Check that `spec.md` and `plan.md` in that directory reflect approved decisions.

## Session records

- Write `docs/adr/<session>.md` using the session name alone, without a
  sequence number. Follow `docs/adr/guardlines.md`. Use one short bullet
  per decision with the choice, alternatives considered and rationale.
  Apply the ADR status rules in AGENTS.md when replacing an earlier decision.
- In `docs/ai/<session>/process.md`, briefly recount the work in chronological
  order. Cover the starting point, approval, AI contributions, difficulties,
  maintainer interventions, corrections made by the agent and verification.
  Link the specification, plan, decisions and transcript.
- Export the visible conversation to `docs/sessions/<session>.md` in its
  original language. Include separate Started and Exported timestamps in
  the header. Use the session creation time from metadata and the actual
  export time, both in Europe/Tallinn with date and 24-hour HH:MM. Label
  the time zone. Refresh Exported on each export. If the start is unknown,
  mark it unavailable. Preserve all User, Assistant update
  and Assistant messages in order, including corrections and approvals.
  Add the logged timestamp to every message heading, including questions
  and progress updates. Use `## User — YYYY-MM-DD HH:MM` with the appropriate
  role and Europe/Tallinn time. Keep log order within each minute. Mark
  missing timestamps as unavailable instead of estimating them.
  Mark sensitive redactions and identify gaps in partial exports.

## Unresolved issues

Reconcile findings from the session and follow-ups at the end of the plan
with the final checks. Only if issues remain unresolved, write one file
at the repository root named `open-issues-<session>.md`. Include outstanding
issues both inside and outside the task scope. Give each a separate section
with affected locations, reproduction steps or observed conditions, expected
and actual behavior, supporting evidence, impact, attempts to resolve it,
why it remains open and a recommended next step. Label uncertain causes.

## PR draft

Write the ignored local draft in `docs/ai/<session>/pr.md`. Include the
approved specification, a change summary and a compact table of criterion,
command or check, result and essential output excerpt. Quote only the lines
needed to substantiate each result. Identify skipped or blocked checks and
their impact. Reference the five permanent session records by repository
path. If an open issues file exists for this session, link it and flag
any limitations affecting acceptance. Keep detailed findings in that file.

Use exactly one of these labels in the Result column for each check.

| Result | Meaning |
| --- | --- |
| `Verified` | The check ran and the evidence confirms the expected result within its scope. |
| `Failed` | The check ran and revealed a mismatch. |
| `Skipped` | An applicable check was deliberately omitted. |
| `Blocked` | An obstacle prevented the check from completing. |
| `Pending` | The check is planned and awaits execution. |
| `N/A` | The check does not apply to this change. |

Keep original wording in quoted command output. Update pending results
when evidence becomes available.

Check paths and compare claims against final changes and latest results.
Report the outcome, paths and limitations in Russian. Leave the PR to the
maintainer.
