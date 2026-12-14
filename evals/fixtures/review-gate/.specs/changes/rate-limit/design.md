# Design Document

## Overview

Add an in-memory per-client rate limiter to the HTTP server. The limiter counts requests per direct client address and rejects excess requests through the existing JSON error helper.

### Change Type

feat

### Design Goals

1. Bound each client to 60 requests per minute.
2. Reuse the existing JSON error contract.

### References

- **REQ-1**: Per-client rate limit

## System Architecture

### DES-1: Rate limit middleware

Wrap the HTTP handler with an in-memory per-client limiter. When a client exceeds 60 requests per minute, the middleware calls `writeError` with HTTP 429.

```mermaid
flowchart TD
    A[Client request] --> B{Limit exceeded?}
    B -->|no| C[Handler]
    B -->|yes| D[writeError 429]
    D --> E[JSON error response]
```

_Implements: REQ-1.1_

## Impact Map

### Coverage Declaration

Coverage: Exhaustive

### Required Touchpoints

| File Path | Status | Evidence | Purpose | Implements |
|-----------|--------|----------|---------|------------|
| main.go | Existing | Verified by Read | Wire the rate limit middleware | DES-1 |
| rate_limit.go | New | Proposed by DES-1 | Implement the per-client limiter | DES-1 |
| rate_limit_test.go | New | Proposed by DES-1 | Verify limit behavior | DES-1 |
| respond.go | Existing | Verified by Read | JSON error helper reused for 429 | DES-1 |

### Known Impact Surface

| Path or Area | Evidence | Why It Matters | Related DES |
|--------------|----------|----------------|-------------|
| main.go | Read | Request handling path | DES-1 |

### Discovery Targets

None; coverage is Exhaustive.

### Out of Scope

| Path or Area | Rationale |
|--------------|-----------|
| respond.go | Existing error helper is reused unchanged |

## Traceability Matrix

| Design Element | Requirements |
|----------------|--------------|
| DES-1 | REQ-1.1 |
