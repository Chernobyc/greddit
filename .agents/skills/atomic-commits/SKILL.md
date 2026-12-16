---
name: atomic-commits
description: Suggest an atomic commit breakdown only when the maintainer asks to split Greddit changes. Read-only advice.
---

# Propose atomic commits

Inspect relevant staged, unstaged and untracked changes in read-only mode.
Leave files and Git state unchanged. The maintainer performs all Git actions.

1. Separate unrelated work. Group the requested changes so each commit
   delivers one complete logical change. Include its tests, migrations
   and generated outputs with the corresponding implementation.
2. Order commits by dependency so the project can build and pass tests at
   each step wherever possible. Explain unavoidable exceptions. Distinguish
   proposed checks from checks actually run on each intermediate state.
3. Reserve a separate final documentation commit for the session ADR,
   specification, plan, AI work summary and chat export. Exclude the ignored
   local PR draft. Account for any open issues report if present.
4. Present a numbered list in Russian. For each commit, give the rationale,
   affected paths, specific hunks when splitting a file, and a suggested
   check. Write the proposed message in English using Conventional Commits
   (`type(scope): summary`, with optional scope). For Codex-assisted work,
   append a blank line and the trailer `Assisted-by: OpenAI Codex`.
5. Check that the proposal covers the intended changes exactly once and
   that no commit depends on a later one.
