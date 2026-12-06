---
description: Handle a request with Spec-Driven Steroids, inferring the next step from the request and the current state
---

Handle this request with Spec-Driven Steroids:

{{args}}

Load and follow the `spec-driven-planner` skill. It owns lane selection, grooming, the lifecycle, phase gates, artifact requirements, traceability, and review.

Do not ask the user to choose a command, a lane, or a phase. Infer the intent from the request and `sds status`:

- a new request starts grooming and planning;
- no request reports the current status and the next action;
- "approve", "go ahead", or "looks good" records the pending approval;
- "change X" revises the plan, re-validates it, and asks again;
- "stop" or "abandon" archives the change;
- "review" runs the read-only review.

If the intent is genuinely ambiguous, ask one short question. Otherwise proceed. The user does not need to know the SDS vocabulary.
