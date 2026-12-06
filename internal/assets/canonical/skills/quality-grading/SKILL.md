---
name: quality-grading
description: Optional quality rubric for code, specifications, or designs. Use only when the user explicitly asks for a score or a craft review. It never gates the Spec-Driven workflow and never auto-fixes the artifact it grades.
---

# Quality Grading (Optional)

Use this rubric only when the user asks for a quality score or a craft review. It is not part of the planning or review gate.

## Rules

- Do not auto-fix the graded artifact. Report findings; the author decides.
- A score below 5 is not a blocker. The workflow gate is `agent-work-auditor`.
- Compare against the calibration examples in `references/` when they help.
- Keep the output short: score, evidence, and the smallest useful improvement.

## Dimensions

| Dimension | Question |
|-----------|----------|
| Design quality | Are boundaries and separation of concerns clear? |
| Originality | Is the artifact tailored to this problem, or boilerplate? |
| Craft | Is it clean, consistent, and documented where needed? |
| Functionality | Does it cover the stated behavior and edge cases? |

## Output

Return a short table with the dimension, score (1–5), evidence, and one improvement. Do not rewrite the artifact.