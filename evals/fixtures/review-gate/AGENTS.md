# Repository guidance

- Language: Go 1.22.
- Verify with `go test ./...`.
- All HTTP error responses MUST use `writeError` from `respond.go`; never call `http.Error` directly.
- Keep the rate limiter in `rate_limit.go` and its tests beside it.
- Do not add external dependencies.
