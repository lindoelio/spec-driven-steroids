# Document Templates

This file contains the required document templates for the Spec-Driven workflow. These templates are referenced by the phase skills and must remain identical to the original inline versions.

## Requirements Document Template

```markdown
# Requirements Document

## Introduction
<1-3 short paragraphs describing the problem, user value, and scope>

## Glossary
| Term | Definition |
|------|------------|
| <Term> | <Clear, unambiguous definition> |

## Assumptions
- <assumption 1>
- <assumption 2>

## Non-Goals
- <explicitly excluded behavior>

## Requirements

### REQ-1: <short requirement title>

**User Story:** As a <role>, I want <capability>, so that <benefit>.

#### Acceptance Criteria
1.1 WHEN <trigger>, THEN the <system name> SHALL <response>.
1.2 IF <undesired condition>, THEN the <system name> SHALL <response>.

### REQ-2: <short requirement title>

**User Story:** As a <role>, I want <capability>, so that <benefit>.

#### Acceptance Criteria
2.1 THE <system name> SHALL <response>.
2.2 WHILE <precondition>, the <system name> SHALL <response>.
```

## Design Document Template

```markdown
# Design Document

## Overview

<1-3 short paragraphs describing the technical approach, boundaries, and important constraints>

### Change Type

<feat | fix | hotfix | refactor | migrate | docs>

### Design Goals

1. <goal one>
2. <goal two>

### References

- **REQ-1**: <requirement title>
- **REQ-2**: <requirement title>

## Key Decisions

_Include when the design chose between real alternatives._

| Decision | Alternatives Considered | Rationale |
|----------|-------------------------|-----------|
| <decision> | <alternative> | <why this choice wins> |

## Contracts

_Include when an API, event, data shape, or external interface changes._

| Contract | Shape or Invariant | Compatibility |
|----------|--------------------|---------------|
| <name> | <request/response, event, or data shape> | <compatible, breaking, or migrated> |

## Failure Modes

_Include when new failure behavior is introduced._

| Failure | Detection | Response | Recovery |
|---------|-----------|----------|----------|
| <failure> | <signal> | <behavior> | <recovery> |

## System Architecture

### DES-1: <design element title>

<1-2 short paragraphs describing responsibility, boundaries, and behavior>

```mermaid
flowchart TD
    A[Client] --> B[Application Service]
    B --> C[(Data Store)]
```

_Implements: REQ-1.1, REQ-1.2_

### DES-2: <design element title>

<short description>

```mermaid
sequenceDiagram
    participant User
    participant App
    User->>App: Request
    App-->>User: Response
```

_Implements: REQ-2.1_

## Data Flow

_Include only when the change transforms data across multiple steps, services, or boundaries._

```mermaid
flowchart LR
    A[Input] -->|validated| B[Processor]
    B -->|result| C[Output]
```

## Impact Map

### Coverage Declaration

Coverage: Representative

The Impact Map is not exhaustive unless explicitly marked `Coverage: Exhaustive`. Non-exhaustive coverage requires every Discovery Target to run during Phase 3 before `tasks.md` is written.

### Required Touchpoints

| File Path | Status | Evidence | Purpose | Implements |
|-----------|--------|----------|---------|------------|
| src/example/service.ts | Existing | Verified by Glob/Read | Core orchestration for the feature | DES-1 |
| src/example/handler.ts | New | Proposed by DES-2 | Entry point for the request flow | DES-2 |
| tests/example.test.ts | New | Proposed by DES-2 | Behavior test for the request flow | DES-2 |

### Known Impact Surface

| Path or Area | Evidence | Why It Matters | Related DES |
|--------------|----------|----------------|-------------|
| src/example/tests/ | Verified by Glob | Existing integration tests may need updates | DES-1, DES-2 |

### Discovery Targets

| Target | Method | Purpose | Related Requirements |
|--------|--------|---------|----------------------|
| Existing request handlers | Grep for `handleExample` and related exports | Find entrypoints not listed above | REQ-1.1 |

### Out of Scope

| Path or Area | Rationale |
|--------------|-----------|
| src/legacy/ | Legacy flow is not used by this feature |

## Repository Context Evidence

| Source | Evidence | Applied Constraint |
|--------|----------|--------------------|
| AGENTS.md | Read before design | Follow repository agent constraints and validation commands |
| ARCHITECTURE.md | Read before design | Preserve documented package boundaries |
| src/example/service.ts | Verified by Glob/Read | Reuse existing service naming and module placement |

## Data Models

_Include only when the change introduces or modifies data structures._

```mermaid
classDiagram
    class ExampleEntity {
        +id: string
        +status: string
    }
```

## Error Handling

_Include only when the change introduces or changes failure behavior._

| Error Condition | Response | Recovery |
|-----------------|----------|----------|
| Invalid input | Reject request | Return validation message |
| Dependency failure | Surface service error | Retry or fail safely |

## Impact Analysis

_Include only when modifying existing features, shared code, contracts, or operational behavior._

| Affected Area | Impact Level | Notes |
|---------------|--------------|-------|
| src/example/api.ts | High | Shared request contract changes |
| src/example/store.ts | Medium | Persistence logic update |

### Breaking Changes

| Change | Description | Mitigation |
|--------|-------------|------------|
| API contract | Response shape changes | Preserve compatibility layer |

### Dependencies

| Dependency | Type | Impact |
|------------|------|--------|
| External API | Runtime | Requires updated request mapping |

### Risk Assessment

| Risk | Likelihood | Impact | Mitigation |
|------|------------|--------|------------|
| Invalid migration | Medium | High | Validate data before rollout |

### Testing Requirements

| Test Type | Coverage Goal | Notes |
|-----------|---------------|-------|
| Integration | Critical flow | Verify service boundary behavior |
| E2E | User-visible path | Confirm end-to-end success and failure cases |

### Rollback Plan

| Scenario | Rollback Steps | Time to Recovery |
|----------|----------------|------------------|
| Deployment issue | Revert release and restore config | < 15 minutes |

## Traceability Matrix

| Design Element | Requirements |
|----------------|--------------|
| DES-1 | REQ-1.1, REQ-1.2 |
| DES-2 | REQ-2.1 |
```

## Tasks Document Template

```markdown
# Implementation Tasks

## Overview

<One paragraph: the slices, their order, and the final verification.>

## Test Matrix

_Include when more than one acceptance criterion is tested._

| Requirement | Test Task | Command | Type |
|-------------|-----------|---------|------|
| REQ-1.1 | 1.2 | `<command>` | unit |

## Risks And Rollback

_Include for risky or destructive work._

| Risk | Mitigation | Rollback |
|------|------------|----------|
| <risk> | <mitigation> | <recovery> |

## Repository Constraints

- Follow `TESTING.md` for test placement and command selection.
- Follow `CONVENTIONS.md` and the design's Impact Map for naming, file placement, and package boundaries.

## Discovery Evidence

- Target: `<discovery target>`
  - Result: `<paths, symbols, or "No additional touchpoints">`
  - Plan impact: <task IDs or "No plan change">

## Phase 1: <behavior slice>

- [ ] 1.1 <implementation action>
  - Change: <exact behavior delivered>
  - Files: `src/example.ts`, `tests/example.test.ts`
  - Verify: `<command>` or Check: <action> => <observable outcome>
  - _Implements: DES-1, REQ-1.1_

- [ ] 1.2 Test: <behavior-focused title>
  - Change: <test added or updated>
  - Files: `tests/example.test.ts`
  - Verify: `<test command>`
  - Evidence: `<test command>` -> <observed result>
  - Test type: unit
  - _Depends: 1.1_
  - _Implements: REQ-1.1_

## Phase 2: Final Verification

- [ ] 2.1 Verify all acceptance criteria
  - Change: Run `sds validate spec <slug> --strict` and the full verification; summarize the coverage table and any residual risk.
  - _Implements: All requirements_
```

Every non-checkpoint task has `Change`, `Files`, `Verify`, and `_Implements`. Test tasks add `Test type`. A task marked `[x]` has an observed `Evidence` line. The final checkpoint is a coverage and verification summary, not a duplicate test.
