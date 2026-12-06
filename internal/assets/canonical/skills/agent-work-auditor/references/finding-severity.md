# Finding Severity

One severity vocabulary, one decision.

| Severity | Meaning | Blocks Approval |
|----------|---------|-----------------|
| `blocking` | A correctness, coverage, traceability, security, or contract defect that makes the change unsafe or incomplete. | Yes |
| `non-blocking` | A real improvement that does not make the change unsafe or incomplete. | No |
| `info` | Context, mentoring, or a good observation. | No |

`Nit:` and `Mentoring:` are labels on non-blocking/info findings, not separate severities.

## Decision Tree

1. Does the finding make the approved behavior missing, wrong, unsafe, or unverifiable?
   - Yes → `blocking`.
   - No → continue.
2. Does the finding identify a concrete improvement the author should make?
   - Yes → `non-blocking`.
   - No → `info`.

## Evidence

Every finding names one of:

- `path:line`
- a diff hunk
- a command and its observed result
- a specific missing artifact or link

A feeling, a preference, or a score is not evidence. Style preferences are non-blocking unless the project's own guide makes them mandatory.

## Read-Only

The reviewer does not apply fixes. It reports the finding and the decision needed. The author or implementer applies the fix; the reviewer re-reviews.