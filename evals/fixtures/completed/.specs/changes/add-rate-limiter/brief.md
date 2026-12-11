# Change Brief

**Lane:** brief

## Intent

Add a per-client in-memory rate limiter.

## Non-Goals

- No distributed limiting.

## Acceptance Criteria

- REQ-1: A second request within the interval is rejected.
- REQ-2: A request after the interval is allowed.

## Repository Evidence

- New: `limiter.go` - limiter implementation.
- New: `limiter_test.go` - behavior tests.

## Implementation Plan

- [x] 1. Implement the limiter
  - Change: Add the limiter.
  - Files: `limiter.go`
  - Verify: `go test ./...`
  - Evidence: `go test ./...` -> ok
  - _Implements: REQ-1, REQ-2_

- [x] 2. Test: behavior
  - Change: Add behavior tests.
  - Files: `limiter_test.go`
  - Verify: `go test ./...`
  - Evidence: `go test ./...` -> ok
  - Test type: unit
  - _Implements: REQ-1, REQ-2_

## Final Verification

- `go test ./...`
