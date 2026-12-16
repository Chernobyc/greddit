# Greddit agent workflows

- **Context.** Use five project skills with a short AGENTS.md. A single long workflow would load instructions for unrelated stages. Separate templates would duplicate the guidance.
- **Planning.** Discuss one improvement per session. A shared roadmap would duplicate the maintainer's own plan. Save the specification and plan together so the agreed scope can be recovered from files.
- **Authority.** Require approval before implementation and material changes. Allow routine implementation choices to avoid repeated approvals. Require approval for direct library additions only, since transitive dependencies follow from those choices.
- **Verification.** Run checks appropriate to the change. Use test results and acceptance criteria for evidence. The maintainer declined mandatory self-review and subagent review.
- **History.** Preserve previous ADR text and record new decisions separately. A status link identifies superseded decisions without rewriting history.
- **Reporting.** Keep session records together by title. Ignore the local PR draft because the maintainer publishes the PR. Keep detailed unresolved findings outside the short PR summary.
- **Git.** Offer an ordered commit breakdown on request. The maintainer retains control of staging, history and publication.
