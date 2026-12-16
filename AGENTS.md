# Greddit

Discuss work in Russian. Write project documents in English and preserve
the original language of exported messages. Take goals, constraints and
decisions from the current session. Handle one improvement per session.

[ADR 0001](docs/adr/0001-architecture-and-distribution.md) records the original
architecture. Record new decisions in a new ADR. Preserve existing ADRs
verbatim except for their status. Update an earlier ADR's status only when
a newly accepted ADR changes one or more of its decisions. Link the new
ADR in the status and indicate whether it supersedes the earlier ADR in
full or in part. Unaffected decisions remain in force.

## Select the current skill

Read only the relevant `.agents/skills/<name>/SKILL.md` when its stage begins.
Consult code, ADRs and past sessions only as needed. Answer standalone
questions directly. For a standalone task, use only the requested stages.

For a full improvement, follow these stages in order.

1. `$planning` — Discuss requirements and choices. Save `spec.md` and `plan.md`
   in `docs/ai/<session>/`. Present both. **Wait for the maintainer to confirm the
   specification and explicitly approve the plan before implementation.**
2. `$implementation` — Execute the approved plan. Return to planning for
   changes to scope or approach and obtain approval of the revised plan.
3. `$verification` — Always verify the final changes after edits. Report
   failed and blocked checks accurately.
4. `$reporting` — Complete the session records and local PR draft. Leave
   the next improvement for a separate session.

## Ownership

Inspect the working tree before editing. Preserve unrelated work and keep
credentials out of artifacts. Use Git only for read-only inspection.
The maintainer handles staging, branches, commits, remotes and PR creation.
Use `$atomic-commits` only when asked to propose a commit breakdown.
