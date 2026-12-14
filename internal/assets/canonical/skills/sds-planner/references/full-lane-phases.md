# Full-Lane Phases

Read this reference only when the full lane is selected. Lane selection and transitions are defined in `lane-selection.md`; artifact formats belong to the phase skills.

## Lifecycle

Default full lane:

`grooming -> plan (requirements + design + tasks) -> Red Team Review (max 2 rounds) -> one plan approval -> implementation -> Code Review -> close`

Strict full lane (opt-in for high-risk work, or when the user asks):

`grooming -> Phase 1 approval -> Phase 2 approval -> Phase 3 approval -> Red Team Review (max 2 rounds) -> Phase 4 approval -> implementation -> Code Review`

- Never skip the requirements, design, or tasks artifacts.
- Before implementation approval, do not write implementation code.
- Before implementation approval, write only the active spec files under `.specs/changes/<slug>/`. Archived snapshots from an approved transition may coexist under `.archive/`.
- Default mode presents all three planning artifacts together after validation and Red Team Review; it does not add three separate human stops.
- Strict mode keeps one planning phase per turn and stops after each phase.
- `strict` is recorded in `.state.json`; the user can request it explicitly.

### Gates

| Gate | Default | Strict |
|------|---------|--------|
| Requirements | Written and validated, no separate human stop | Human approval |
| Design | Written and validated, no separate human stop | Human approval |
| Tasks | Written and validated, no separate human stop | Human approval |
| Red Team Review | Up to two rounds (full audit, then focused re-review); `ESCALATE` on a second FAIL before plan approval | Same |
| Plan approval | One human approval for the complete plan | Phase 4 approval after Phase 3 |
| Code Review | Sub-agent or inline review after implementation | Same |

### Stop Rule

- Default: after writing and validating all three artifacts and running Red Team Review, stop once and ask for plan approval.
- Strict: after each planning phase, stop and ask for approval of that phase.
- Treat approval as explicit only when the user clearly says to proceed, continue, or approve.
- If approval is missing or ambiguous, stop and wait.

If the user asks for direct implementation, respond with:

"SDS requires an approved planning artifact before implementation. I will groom the request, write the plan, validate it, and ask once for approval. For implementation without planning, use the host harness outside SDS."

## Workflow

This section applies only to the full lane.

At the start of every turn, call `sds status` and `sds next` for the active slug. Use the reported state instead of inferring the phase from the conversation. Record approvals with `sds approve`; run `sds guard --pre-approval` before requesting plan approval.

For strict mode or unusually long work, read `sds-task-implementer/references/long-running.md` to checkpoint progress. The default lane already uses `.state.json` and `tasks.md` as its durable queue.

### Mandatory Context Preflight

Before invoking any phase-specific skill, you MUST collect and pass repository context into that skill invocation:

- Read available project guideline files relevant to the phase (`AGENTS.md`, `ARCHITECTURE.md`, `CONVENTIONS.md`, `TESTING.md`, `SECURITY.md`).
- For design and implementation phases, inspect targeted existing code patterns with `Glob`, `Grep`, and `Read` before proposing file placement, abstractions, naming, or tests.
- Summarize the applicable constraints and pattern evidence in the phase artifact or implementation notes.
- If guidelines and code evidence conflict, stop and resolve the conflict before continuing.

### Phase Orchestration

When invoking a full-lane planning skill (requirements, design, or tasks), follow this sequence. Implementation follows the approved execution scope instead of stopping after every task:

1. Run the mandatory context preflight
2. Invoke the phase skill with the collected context
3. Wait for the skill to produce its artifact
4. Write the artifact to the appropriate file path
5. Run the Unified Quality Gate (see shared protocol)
6. **STOP** — Do NOT invoke the next skill or continue to the next phase
7. Summarize the artifact, declare verdict, and ask for explicit human approval

The skill's output does NOT mean the phase is complete. You MUST stop after the Quality Gate and await approval before proceeding.

### Phase 1: Requirements

Invoke the `sds-requirements-writer` skill.

1. Propose a short, URL-friendly slug.
2. Use the user request as input for `.specs/changes/<slug>/requirements.md`.
4. Run the mandatory context preflight for `requirements` and pass the results to the skill.
5. Invoke the `sds-requirements-writer` skill.
6. The phase skill writes `.specs/changes/<slug>/requirements.md`; the orchestrator does not write it a second time.
7. Confirm the file exists and run the Unified Quality Gate.
9. In strict mode, **STOP** and ask for Phase 1 approval. In default mode, continue to Phase 2 after the artifact passes validation and keep the summary for the single plan approval.

### Phase 2: Design

Invoke the `sds-technical-designer` skill.

1. Use approved `requirements.md` as the source of truth.
3. Run the mandatory context preflight for `design` and pass the results to the skill.
4. Invoke the `sds-technical-designer` skill.
5. The phase skill writes `.specs/changes/<slug>/design.md`; the orchestrator does not write it a second time.
6. Confirm the file exists and run the Unified Quality Gate.
8. In strict mode, **STOP** and ask for Phase 2 approval. In default mode, continue to Phase 3 after the artifact passes validation.

### Phase 3: Tasks

Invoke the `sds-task-decomposer` skill.

1. Use approved `requirements.md` and `design.md`.
3. Run the mandatory context preflight for `tasks` and pass the results to the skill.
4. If Impact Map coverage is not `Exhaustive`, execute every `Discovery Target` before decomposition and record Target, Result, and Plan impact evidence.
5. If discovery changes approved architecture, public contracts, scope, security posture, or operational risk, stop and return to Phase 2 review.
6. Invoke the `sds-task-decomposer` skill with the completed discovery evidence.
7. The phase skill writes `.specs/changes/<slug>/tasks.md` with `## Discovery Evidence` when coverage is non-exhaustive. Do not emit a discovery/inventory implementation task.
9. Ensure every implementation-bearing phase contains at least one `Test:` task.
10. Run the Unified Quality Gate.
11. In strict mode, **STOP** and ask for Phase 3 approval. In default mode, continue to Red Team Review.

### Red Team Review

**Triggered after the tasks artifact is validated, before plan approval.** In strict mode this is after Phase 3 approval; in default mode it is before the single plan approval.

This is an adversarial review of the complete specification (`requirements.md`, `design.md`, `tasks.md`), performed in a fresh reviewer session whenever the host supports sub-agent spawning or a separate session. The gate is capped at **two review rounds**; never launch a third round automatically.

**Platform detection:** When any sub-agent spawning or separate-session capability exists, the review MUST run in a fresh session and must not receive the author's conversation. Otherwise fall back to structured inline adversarial review and disclose that it is not independent.

**Round 1 — full adversarial audit:**

Launch a Red Team reviewer through the host's spawning interface. Adapt role and parameter names to that interface:

- `subagent_type`: `general`
- `description`: `Red Team Review for <slug> (Round 1)`
- Prompt: provide a standalone brief containing:
  - The three spec artifact paths: `.specs/changes/<slug>/requirements.md`, `.specs/changes/<slug>/design.md`, `.specs/changes/<slug>/tasks.md`.
  - The Round 1 Red Team Reviewer role instructions below.
  - Instruction to return a structured verdict (`PASS`, `PASS_WITH_NOTES`, or `FAIL`) with classified findings.

**Red Team Reviewer role (Round 1):**
- Read all three spec artifacts.
- Use the Red Team questions in `sds-reviewer/artifacts/{requirements,design,tasks}.md` as guidance, not as a quota.
- Focus on **cross-artifact** issues: traceability gaps, requirement↔design mismatches, task coverage holes, scope creep, ambiguous acceptance criteria.
- Classify findings with `sds-reviewer/references/finding-severity.md`. A `blocking` finding must identify a deterministic defect with concrete evidence (path:line, command result, or contradiction); preferences, optional hardening, and speculative concerns are `non-blocking`.
- A clean audit with zero findings is valid; never invent weaknesses to satisfy a quota.
- Blocking findings must be resolved before implementation starts.

**Round 1 verdict:**
- `PASS` — No blocking findings. Proceed to plan approval.
- `PASS_WITH_NOTES` — No blocking findings, non-blocking concerns documented. Proceed to plan approval.
- `FAIL` — Blocking findings exist. Fix only the blocking findings in the artifacts, revalidate with `sds validate spec <slug> --strict`, then run Round 2.

**Round 2 — focused re-review:**

When Round 1 returns `FAIL`, launch one fresh reviewer session with:

- The Round 1 blocking findings, including each `ID`, evidence, and decision needed.
- The three artifact paths and the sections or tasks changed since Round 1.
- The Round 2 Red Team Reviewer role instructions below.

Do not pass the author's transcript, rationale, or draft fixes.

**Red Team Reviewer role (Round 2):**
- Verify each Round 1 blocking finding is resolved; report its `ID` with `resolved` or `unresolved` and evidence.
- Check only for regressions introduced by the fixes in the changed sections or tasks.
- Do not run a new full audit, open unrelated issues, or raise design preferences.
- Return the same structured verdict. A new `blocking` finding is allowed only when it is a deterministic regression caused by the fixes or a Round 1 blocker that remains unresolved.

**Round 2 verdict:**
- `PASS` — No blocking findings. Proceed to plan approval.
- `PASS_WITH_NOTES` — No blocking findings, non-blocking concerns documented. Proceed to plan approval.
- `FAIL` — Set the Red Team gate outcome to `ESCALATE` and stop. Do not launch another reviewer.

**ESCALATE:**

When Round 2 still has blocking findings, stop and present the remaining findings with exactly three options:

1. **Fix specific findings** — the user selects which findings to fix; fix only those. Do not start another review automatically. Run a focused verification of the selected findings only if the user explicitly requests one.
2. **Approve with documented risk** — record the unresolved blocking findings verbatim in the plan's risk or assumptions section (`### Risk Assessment` in `design.md` or `## Risks And Rollback` in `tasks.md`), cite them in the approval question, and wait for explicit user approval before `sds approve --phase plan`.
3. **Slice scope** — narrow or split the scope and return to grooming or lane selection for the chosen slice.

While in `ESCALATE`, do not record plan approval or write implementation code. A reviewer invocation failure (quota, rate limit, tool error) is not a finding: retry once, then `ESCALATE` with the infrastructure limitation instead of switching silently to inline review.

**Inline fallback:**
- If spawning is unavailable from the start, perform the same two-round protocol yourself: Round 1 full adversarial review, then Round 2 focused verification limited to the Round 1 blocking findings and regressions. Label the review inline, not independent.

After Red Team Review passes (`PASS` or `PASS_WITH_NOTES`), ask the user once: `Red Team Review: PASS. Approve the plan for implementation?`

### Phase 4: Implementation

**Only enter Phase 4 after explicit human plan approval and either a passing Red Team Review or the user's explicit decision to approve with documented risk after `ESCALATE`.** In strict mode, that approval is Phase 4 approval after Phase 3.

Invoke the `sds-task-implementer` skill.

- Use `requirements.md`, `design.md`, and `tasks.md` as the source of truth.
- Run the mandatory context preflight for `implementation` before selecting the first task.
- Pass the human-approved execution scope to the implementer skill; its scope hierarchy is authoritative. Do not independently narrow or expand it.
- Update task status in `tasks.md` per task:
  - mark `[~]` when starting
  - mark `[x]` only after verification succeeds
  - save the file immediately after each status change
- Keep REQ and DES IDs inside `_Implements:` traceability tags in `tasks.md`; use behavior-focused names for tests and test cases.
- Every implementation task carries `Change`, `Files`, and `Verify`; every completed task carries `Evidence`.
- Run the task's `Verify` command or the smallest meaningful verification, record the observed result in `Evidence:`, and only then mark it complete.
- If implementation discovers additional in-scope work under existing `REQ-*`/`DES-*`, use the Task Amendment Protocol in `tasks.md` instead of treating it as scope creep.
- If discovered work changes requirements, architecture, public contracts, migration scope, security posture, or operational risk, stop for mini-review before proceeding.
- Continue within that scope unless blocked by a real conflict, failed verification, or material ambiguity.
- After all implementation tasks complete, trigger Code Review.

### Code Review

**Triggered after all tasks in `tasks.md` are marked `[x]`.**

The review is read-only. The reviewer does not edit code or spec artifacts; the implementer applies fixes and the reviewer re-reviews.

**Before spawning the reviewer**, run `sds validate spec <slug> --strict` and the repository's full verification command. Record the observed results. A review cannot approve unobserved or failed required verification.

**Platform detection:** When any sub-agent spawning or separate-session capability exists, the review MUST run in a fresh session with no author transcript. Otherwise perform the same checklist inline and label it `Review mode: inline adversarial`.

**Sub-agent delegation protocol:**

- `subagent_type`: `general`
- `description`: `Code Review for <slug>`
- Prompt: provide a standalone brief containing:
  - The spec artifact paths.
  - The changed files from `git diff --name-only` against the base branch.
  - The observed strict validation and full verification results.
  - Instruction to load `sds-reviewer` in `code` mode and return its structured verdict.
  - Explicit instruction: **do not edit any file**.

**Code Reviewer role:**
- Read the spec artifacts, the diff, and the observed verification evidence.
- Load `sds-reviewer` with mode `code`.
- Check behavior against `REQ-*` and `DES-*`, tests, error handling, security, scope, and over-engineering.
- Return `APPROVE`, `APPROVE_WITH_NOTES`, or `REQUEST_CHANGES` with evidence.

**If changes are requested:** the implementer fixes the blocking findings, re-runs the affected verification, and the reviewer performs one focused follow-up review. Do not edit approved spec artifacts to make a finding disappear.

After Code Review passes, declare: `Implementation complete. Code Review: APPROVE.`

## Traceability Rules

- Preserve traceability across the full flow:
  - requirements use `REQ-*`
  - design uses `DES-*`
  - tasks link work through `_Implements:` tags
- Do not invent alternate traceability ID systems.

## Key Behaviors

- Always validate via CLI before presenting a planning artifact as complete.
- Never claim validation passed unless the command was actually run against the written file and its output was observed.
- Explicitly invoke the specialized skill for each phase.
- Write planning artifacts first, then ask for approval between phases.
- After a planning artifact is written, stop immediately and wait for approval.
- **Never invoke the next planning-phase skill immediately after one completes.** Always stop, summarize, and ask for approval first.
- During implementation, do the work directly and ask only when blocked or when approval is required to move into Phase 4.
- Never batch task status updates.

## Constraints

- **Never skip the approval gate**: In either lane, you MUST stop after writing the planning artifact and wait for explicit approval before implementation or the next full-lane phase.
- In the full lane, do not edit files outside `.specs/changes/<slug>/` before Phase 4 approval.
- Do not write implementation code before the selected lane's explicit implementation approval.
- Keep wrapper behavior aligned with the universal skills rather than adding platform-specific process rules.
