# Change Brief

**Lane:** brief

## Intent

Add a per-client rate limiter to the public `/health` endpoint so a single client cannot exhaust the service. The previous session stopped after choosing the lane.

## Non-Goals

- No distributed rate limiting.
- No changes to the response body.

## Acceptance Criteria

- REQ-1: Requests above the configured limit receive HTTP 429.

## Repository Evidence

- Existing: `main.go` - the only handler.

## Implementation Plan

- [ ] 1. Add the limiter
  - Change: Wrap the handler in an in-memory token bucket.
  - Files: `main.go`
  - Verify: `go test ./...`
  - _Implements: REQ-1_

## Final Verification

- `go test ./...`
