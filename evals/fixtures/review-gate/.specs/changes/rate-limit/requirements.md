# Requirements Document

## Introduction

Add a per-client request rate limiter to the HTTP server so abusive clients receive a JSON 429 response.

## Glossary

| Term | Definition |
|------|------------|
| Client | A direct remote IP address making HTTP requests. |

## Assumptions

- The service runs as a single process.

## Non-Goals

- Distributed rate limiting.

## Requirements

### REQ-1: Per-client rate limit

**User Story:** As a service operator, I want each client limited to 60 requests per minute, so that one client cannot exhaust the server.

#### Acceptance Criteria

1.1 WHEN a client exceeds 60 requests in one minute, THEN the service SHALL respond with HTTP 429 and a JSON error body written by writeError.
