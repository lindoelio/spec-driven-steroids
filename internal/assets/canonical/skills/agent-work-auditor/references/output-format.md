# Output Format

The review report is read-only. It cites evidence and returns one verdict.

## Markdown

```markdown
# Review — {mode}

**Scope:** {artifacts or diff}
**Review mode:** independent | inline adversarial
**Verdict:** APPROVE | APPROVE_WITH_NOTES | REQUEST_CHANGES

## Summary
{2–3 sentences}

## Blocking Findings
| ID | Category | Evidence | Decision Needed |
|----|----------|----------|-----------------|

## Non-Blocking Findings
| ID | Category | Evidence | Note |
|----|----------|----------|------|

## Verification Observed
| Command | Result |
|---------|--------|

## Notes
- {limitations, unavailable checks, residual risk}
```

## JSON

```json
{
  "mode": "spec | code | quality | migration",
  "scope": "{path or diff}",
  "reviewMode": "independent | inline",
  "verdict": "APPROVE | APPROVE_WITH_NOTES | REQUEST_CHANGES",
  "findings": [
    {
      "id": "F1",
      "severity": "blocking | non-blocking | info",
      "category": "correctness | coverage | traceability | scope | security | maintainability | contract",
      "evidence": "path:line or command + observed result",
      "decision": "what the author must decide or change",
      "owner": "author | reviewer | none"
    }
  ],
  "verification": [
    { "command": "...", "result": "passed | failed | not run" }
  ],
  "notes": []
}
```

A missing or failed required verification cannot be approved with notes. It is `REQUEST_CHANGES`.