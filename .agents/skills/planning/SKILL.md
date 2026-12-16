---
name: planning
description: Discuss a Greddit improvement, write its specification and agree on an implementation plan before editing.
---

# Plan one improvement

## Investigate before discussion

Derive the goal and constraints from the current session. Inspect relevant
code, tests and decisions before proposing solutions. Identify current
behavior, likely problems and gaps in coverage. Summarize findings in Russian
with references to the evidence. Ask about unresolved requirements.

## Discuss decisions

For each significant technical decision, compare two viable options against
the same task-specific criteria. Give the pros and cons of each, recommend
one and explain why. If only one option is viable, explain the constraint
instead of inventing an alternative.

Challenge the maintainer's proposal whenever evidence suggests a better
solution, an architectural risk or a conflict with requirements. Explain
the likely impact and suggest a remedy. Distinguish evidence from assumptions.
Agree on requirements and decisions with the maintainer.

## Write the specification

Use the session title as a single path component. Replace path separators
with hyphens. Ask for a distinct name if missing, unsafe or already taken
by another task. Write `docs/ai/<session>/spec.md` in English using all
seven sections. Keep the detail proportional to the task.

- **Context** describes the current behavior and problem.
- **Goals** lists the intended outcomes.
- **Non-goals** defines what stays outside this session.
- **Requirements** records agreed behavior and constraints.
- **Technical decisions** summarizes choices, alternatives and rationale.
- **Acceptance criteria** gives each observable outcome a stable ID.
- **Verification strategy** maps each ID to a check and expected result.

## Obtain approval

Before requesting approval, save the English implementation plan in
`docs/ai/<session>/plan.md` alongside `spec.md`. Connect each ordered step
to affected files, acceptance criteria and checks. Explain relevant risks
and recovery steps. Save revisions before presenting them for approval.

Link both files in chat and present them together in Russian.
Request confirmation of the specification
and explicit approval of the plan. Wait before implementation. Revise both
as needed and identify changes when requesting approval again.
