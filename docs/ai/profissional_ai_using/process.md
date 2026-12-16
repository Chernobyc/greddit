# Creating the Greddit agent workflows

16 December 2026

1. The agent inspected the repository and drafted a workflow, separate templates
   and a voting example. The maintainer specified one task per session,
   Russian discussion, English documentation and explicit plan approval.
2. The maintainer rejected a shared roadmap and retained Git and PR ownership.
   The agent moved the draft PR into the task directory and narrowed the
   ignore rule to that file.
3. The maintainer requested smaller instructions loaded as needed. The agent
   replaced the preliminary documents with five skills. The sandbox required
   approval to write under `.agents/`. The agent corrected an initial directory
   placement error and verified all five files in the discovery directory.
4. The maintainer clarified how to preserve earlier ADRs and confirmed the rules
   for each skill. The agent updated the instructions accordingly. The optional
   AI review workflow discussed later was left out.
5. The maintainer requested a saved plan after the skills had been written.
   The agent updated every stage and reconstructed this session's specification
   and plan at handoff. Approval in this session covered individual decisions.
6. The agent checked the committed instructions in `e2538a3`, skill metadata,
   Task commands, record links, transcript and ignore rules. Application
   tests were outside this documentation-only change.

See the [specification](spec.md), [plan](plan.md),
[decisions](<../../adr/profissional_ai_using.md>) and
[conversation](<../../sessions/profissional_ai_using.md>).
