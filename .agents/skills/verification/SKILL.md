---
name: verification
description: Verify Greddit changes after edits or on request and collect evidence against the current acceptance criteria.
---

# Verify the final state

Match checks to the affected behavior and the session's acceptance criteria.
Skip separate self-review and subagent review. For a standalone verification
request, respect its scope and report findings without starting implementation.

## Select checks

For code changes, run focused tests and these commands from the repository root.

```sh
docker compose run --build --rm tools task check
docker compose run --build --rm tools task test build
```

The first covers line endings, formatting, generated output and lint.
The second runs Go tests and builds the application.

- For changes to application behavior, run `task test:integration` with Go,
  Task and Docker. See the integration job in `.github/workflows/ci.yml`
  for the container setup.
- For UI changes, exercise the affected flow in a browser. Check both regular
  form submissions and HTMX responses where applicable.
- For dependency changes, run `docker compose run --build --rm tools task security`
  for govulncheck. Leave Trivy image scanning to CI.
- For documentation changes, verify paths, links and commands against sources.

## Resolve failures during implementation

Classify each failure by relevance to the task, regardless of when it arose.

- Fix task-related errors immediately, including pre-existing ones. Rerun
  the failed check and other checks affected by the fix until they pass or
  a concrete blocker remains. If the fix changes an agreed decision or plan,
  obtain approval for the revision before proceeding with the affected work.
- Report unrelated errors separately and append them to the follow-up section
  at the end of `docs/ai/<session>/plan.md`. Include the failing check, evidence and
  impact. Leave unrelated code unchanged and continue independent checks.

Record commands, observed results and concise evidence per criterion. Report
any remaining failures and blocked checks, including unrelated failures.
Mark incomplete verification explicitly.
