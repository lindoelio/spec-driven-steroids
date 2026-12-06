---
name: code-review-hardening
description: Deprecated compatibility shim. Code review is merged into agent-work-auditor mode code. Load agent-work-auditor for any review request.
---

# Code Review Hardening (Compatibility)

This skill is merged into `agent-work-auditor`.

Do not maintain a second review workflow here. Load `agent-work-auditor` with mode `code` and follow its read-only contract, finding schema, and verdicts.

The former checklists remain available under `agent-work-auditor/references/code-review.md` and `agent-work-auditor/references/change-type-strategies.md`. The review still reads `CONVENTIONS.md` when it exists.