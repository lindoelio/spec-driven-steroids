# Finding Severity

One severity vocabulary, one decision.

| Severity | Meaning | Blocks Approval |
|----------|---------|-----------------|
| `blocking` | A deterministic defect with concrete evidence that makes the change fail a required gate, contradict the artifacts or repository rules, violate security or permissions, or leave required behavior missing or unverifiable. | Yes |
| `non-blocking` | A real improvement, design preference, optional hardening, or speculative concern that does not deterministically break or make the change unsafe. | No |
| `info` | Context, mentoring, or a good observation. | No |

`Nit:` and `Mentoring:` are labels on non-blocking/info findings, not separate severities.

## Decision Tree

1. Can you name the concrete failure the finding causes — the exact contradiction, the command or gate that breaks, the path:line rule violated, or the required behavior left uncovered — and cite evidence?
   - No → it is not `blocking`; continue.
2. Does the finding make the approved behavior missing, wrong, unsafe, or unverifiable?
   - Yes → `blocking`.
   - No → continue.
3. Does the finding identify a concrete improvement the author should make?
   - Yes → `non-blocking`.
   - No → `info`.

`blocking` requires a deterministic defect, not a plausibility argument. A design preference, an optional refactor, extra hardening, a speculative edge case, documentation polish, or "the plan could be more detailed" is `non-blocking` unless it contradicts a cited requirement or repository rule or deterministically breaks a named verification.

A clean review with zero findings is valid. Never invent or inflate findings to reach a quota.

## Evidence

Every finding names one of:

- `path:line`
- a diff hunk
- a command and its observed result
- a specific missing artifact or link

A feeling, a preference, or a score is not evidence. Style preferences are non-blocking unless the project's own guide makes them mandatory.

## Read-Only

The reviewer does not apply fixes. It reports the finding and the decision needed. The author or implementer applies the fix; the reviewer re-reviews.
