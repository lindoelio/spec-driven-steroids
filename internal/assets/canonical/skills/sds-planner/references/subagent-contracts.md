# Subagent Contracts

One handoff contract, used by Red Team Review, Code Review, and parallel implementation. Adapt argument names to the host; do not add a second contract per phase.

## Context Bundle

Provide only what the subagent cannot discover cheaply:

- The task or review scope.
- Artifact paths (`brief.md` or `requirements.md`, `design.md`, `tasks.md`).
- The task block with `Change`, `Files`, `Verify`, `_Depends`, `_Implements`.
- The changed files or diff for a code review.
- For a focused re-review, the prior blocking findings with their IDs, evidence, and decisions, plus the artifact sections or tasks changed since the previous round.
- The observed verification commands and results.
- The host capabilities (subagents, shell, search) and whether review is independent or inline.
- The relevant project guideline paths, not full copies unless the phase needs them.

Do not paste the entire repository or every skill. The subagent can read the paths it needs.

## Review Independence

- A review runs in a fresh session whenever the host supports sub-agent spawning or a separate session.
- Pass only artifact paths, the diff, and observed evidence. Never pass the author's transcript, rationale, or draft findings.
- Red Team Round 2 is a focused re-review, not a second full audit: the reviewer verifies each prior blocking finding and checks only the changed sections or tasks for regressions. It does not open unrelated issues or design preferences.
- Inline review is a fallback. Label it `Review mode: inline adversarial`.

## Required Return

- Changed files (implementation) or findings (review).
- For a focused re-review, each prior finding ID marked `resolved` or `unresolved` with evidence, plus any regression in the changed areas.
- Verification outcome with observed evidence.
- Task status or verdict.
- Discovery notes or blockers.

## Ownership

- The orchestrator owns `tasks.md` writes in parallel execution.
- The reviewer never edits code or approved artifacts.
- A worker returns evidence; the orchestrator records the status.