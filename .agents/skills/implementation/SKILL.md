---
name: implementation
description: Implement an approved Greddit plan using the current session specification. Skip for proposals and read-only review.
---

# Implement the agreed change

## Stay within the approved scope

Read `spec.md` and `plan.md` in `docs/ai/<session>/`. Check that the
maintainer approved the current plan in chat.
Choose minor implementation details independently. If requirements,
architecture, agreed decisions or the plan must change, discuss the change
and obtain approval for the revised plan before continuing affected work.

Report unrelated issues to the maintainer when found. Append them to a
separate follow-up section at the end of `docs/ai/<session>/plan.md`. Describe the
impact and location. Keep them outside the approved steps and leave them
unmodified unless explicitly added to scope.

Obtain approval for each new direct third-party library unless already
approved in the plan. Transitive dependencies need no separate approval.

## Write and test the change

Follow existing conventions. Apply KISS, DRY and YAGNI. Prefer simple code,
reuse established behavior and avoid speculative abstractions. Write comments
and documentation in English. Explain rationale and non-obvious behavior.

Use test-driven development where practical. For bug fixes, first reproduce
the problem with a failing test, then fix it and rerun the test. If automated
reproduction is infeasible, explain why and record a repeatable manual check.

## Apply relevant Greddit conventions

- For HTTP changes, check wiring in `internal/app` and the feature handler.
  Keep business rules and ownership checks in the service.
- For persistence, use Goose migrations in `migrations/` and SQL in
  `queries/`. Account for existing data and constraints.
- For UI changes, edit templ sources in `web/`. Preserve ordinary form
  submissions alongside HTMX where supported.
- After generator input changes, run
  `docker compose run --build --rm tools task generate`. Review changes to
  `internal/database/sqlc/` and `*_templ.go` with their sources.

Proceed to verification after editing.
