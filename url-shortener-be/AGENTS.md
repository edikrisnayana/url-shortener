# Agent guidance

Read `README.md` for local setup, API behavior, and configuration before changing the application.

## Code organization

- Keep the executable and composition root in `cmd/api`; application packages belong under `internal/`.
- Preserve the current dependency flow: Gin controller → `service.LinkService` → `service.LinkRepository` → PostgreSQL repository. The contracts are defined in `internal/service/link_service.go`; avoid creating duplicate interfaces in consumers.
- Keep entity fields, domain errors, and URL validation in `internal/entity`. Keep HTTP status and JSON error mapping in `internal/controller`.
- Pass `context.Context` through service and repository calls. Use parameterized SQL for database queries, and do not return internal database details in HTTP error responses.
- Put schema changes in a new, sequentially numbered SQL file under `migrations/`; update setup documentation when migration or configuration steps change.

## Changes and verification

- Follow the existing Go formatting and package conventions; add or update tests alongside the package whose behavior changes.
- Use fakes for service/controller unit tests. PostgreSQL repository integration tests may require `DATABASE_URL` and an applied schema.
- For behavior changes, run the focused package tests first, then `go test ./...` and `go vet ./...` when practical.
- Keep `README.md` and this file consistent with the implemented behavior. Never add real credentials or secrets to source or documentation.