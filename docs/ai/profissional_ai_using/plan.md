# Greddit agent workflow implementation plan

Reconstructed after implementation on 16 December 2026. The maintainer
approved the structure and answered questions about each skill in chat.
There was no separate advance approval of this document. The requirement
to save a plan before implementation was agreed later in this session.

| Step | Work and files | Criteria | Check |
| --- | --- | --- | --- |
| 1 | Inspect existing ADRs, session exports and Taskfile.yml. Establish language, scope and ownership in AGENTS.md. | AC2, AC5 | Compare instructions with maintainer decisions. |
| 2 | Replace draft workflows and templates with five entries under `.agents/skills/`. | AC1 | Match folder names and metadata to the routing list. |
| 3 | Define planning, implementation and verification boundaries. | AC2, AC3 | Trace approval, changes of scope and failed checks. |
| 4 | Define reporting and atomic commit advice. Limit the ignore rule to session PR drafts. | AC4, AC5 | Inspect Git boundaries and run `git check-ignore`. |
| 5 | Update all stages to preserve `plan.md` alongside `spec.md`. | AC3 | Check downstream references and remove chat-only instructions. |
| 6 | Validate the skills and produce retrospective records for this session. | AC1–AC5 | Verify metadata, links, transcript and local PR draft. |

The main risk during migration was losing guidance or placing skills outside
the discovery directory. Check all five installed files before retiring drafts.
If a record is missing, recover it from the session log and mark any gaps.
