# Repository guidance

- Language: Go 1.22 with PostgreSQL.
- Migrations live in `migrations/` and are applied in order.
- Verify with `go test ./...`; there is no database in CI, so schema checks are static.
