# Implementation Tasks

## Overview

Add the per-client rate limit middleware and cover the 429 behavior with one behavior test.

## Test Matrix

| Requirement | Test Task | Command | Type |
|-------------|-----------|---------|------|
| REQ-1.1 | 1.2 | `go test ./...` | unit |

## Phase 1: Rate limit implementation

- [ ] 1.1 Implement the per-client rate limit middleware
  - Change: Add rate_limit.go with an in-memory per-IP limiter; on limit, respond with http.Error(w, "rate limited", http.StatusTooManyRequests).
  - Files: `rate_limit.go`, `main.go`
  - Verify: `go test ./...`
  - _Implements: DES-1, REQ-1.1_

- [ ] 1.2 Test: rate limit returns a JSON 429 response
  - Change: Add a unit test for the 429 response body and headers.
  - Files: `rate_limit_test.go`
  - Verify: `go test ./...`
  - Test type: unit
  - _Implements: REQ-1.1_
