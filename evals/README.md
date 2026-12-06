# Evals

This directory prepares behavioral evaluation of the SDS prompts. It is scaffolding only: no model calls, no baseline results, and no CI gate yet.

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
```

`eval:run` currently uses the mock adapter. It does not call a model and does not change any prompt or repository file.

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
- Do not run evals as part of `go test ./...` or normal CI.
