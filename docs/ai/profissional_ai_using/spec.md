# Greddit agent workflows

Retrospective specification for the session of 16 December 2026.

## Context

The maintainer plans roughly twelve improvements, each discussed in a separate
session. Agents need a consistent process while loading only relevant guidance.

## Goals

Keep decisions with the maintainer, make each task verifiable and preserve
the reasoning and evidence needed to understand the resulting PR.

## Non-goals

Application changes, a shared roadmap, automated PR review, Git operations
that change repository state and PR publication are outside this task.

## Requirements

- Discuss in Russian. Write project documents in English and preserve the
  original conversation language. Derive scope from the current session.
- Investigate first. Compare two viable options per significant decision
  when available, explain trade-offs and challenge unsupported assumptions.
- Save the specification and plan together before requesting approval.
  Wait for agreement on both. Revisit material changes with the maintainer.
- Follow project conventions, use test-driven development where practical
  and obtain approval for new direct libraries. Verify edits and fix related
  failures. Record unrelated findings separately at the end of the plan.
- Document decisions, AI contributions and the conversation. Prepare a local
  PR draft with test evidence. Detail unresolved findings in a separate
  root file only when needed. Offer commit advice only on request.

## Technical decisions

Use a short AGENTS.md and five project skills. Keep the plan and specification
in the task directory. Preserve earlier ADRs except for applicable status
changes. The maintainer owns Git operations and PR creation.

## Acceptance criteria

- AC1. All five skill names resolve to valid project skills.
- AC2. The workflow requires approval before implementation and checks after edits.
- AC3. The four development stages agree on the plan location and handoff.
- AC4. The session has five permanent records and one ignored PR draft.
- AC5. Commit advice remains optional and read-only.

## Verification strategy

Validate skill metadata and match the catalog to AGENTS.md (AC1). Trace the
approval and verification rules, plan references and commit boundaries in
the instructions (AC2, AC3, AC5). Verify record paths, links, transcript
coverage and Git ignore behavior (AC4).
