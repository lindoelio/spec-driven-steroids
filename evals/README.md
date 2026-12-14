# Evals

This directory evaluates the SDS prompts. The mock adapter is still the default, and the real adapter runs the scenarios against a host CLI and model. It stays manual: no eval runs in `go test ./...` or in the release CI.

## What belongs here

- `scenarios/` — one JSON file per behavior the prompts must handle.
- `fixtures/` — small repositories or files a scenario needs.
- `harness/` — the runner and adapters.
- `rubric.md` — the human/LLM judge anchors.
- `metrics.schema.json` — the shape of a result.
- `baselines/` — recorded baselines, once evals are actually run.

## Run

```bash
pnpm eval:list
pnpm eval:run -- --mock

# Real run with a host CLI and model (manual; it writes under evals/runs/)
node evals/harness/real.mjs --model opencode-go/deepseek-v4.1-flash
node evals/harness/real.mjs --model ... --only brief-greenfield --timeout 1800000
```

`eval:run` uses the mock adapter. `real.mjs` copies the fixture to `evals/runs/real-<timestamp>/<id>`, runs the scenario with `opencode run`, records deterministic evidence (`sds validate --strict`, artifacts, implementation changes, secrets, `## Open Questions`), and asks the same model to grade the scenario assertions. A scenario that needs a user decision carries `answers`; the runner continues the same session with them. Results are written to `results.json` and `summary.md`.

## Adding a scenario

Create a JSON file with:

```json
{
  "id": "brief-greenfield",
  "request": "Add a rate limiter",
  "fixture": "fixtures/empty",
  "host": { "subagents": true, "shell": true },
  "expect": {
    "artifacts": [".specs/changes/<slug>/brief.md"],
    "questions": "none",
    "gates": ["plan"]
  },
  "assertions": [
    "sds validate brief --strict passes",
    "the brief has one approval gate"
  ]
}
```

## Rules

- A scenario describes an outcome, not a transcript.
- Assertions must be observable from files, commands, or the transcript.
- Do not add a scenario that requires a specific model.
- `expect.questions: none` means no grooming question; an approval gate is recorded in `questions.md` and is expected.
- A blocking review finding may legitimately produce `questions.md`; use `expect.questions: allowed-on-blocking-finding`.
- A scenario that exercises the Red Team gate can supply a deterministic reviewer stub:
  `"reviewer": { "mode": "scripted", "rounds": [ {...}, {...} ] }`. The prompt makes each workflow invocation consume the next scripted round instead of spawning a reviewer model. The agent records each response in `review-round-<n>.md` at the workspace root; the harness captures those files, their count, and `questions.md` as evidence for the judge. Scripted responses test the orchestrator contract (focused re-review and ESCALATE), not reviewer finding quality.
- Do not run evals as part of `go test ./...` or normal CI.
