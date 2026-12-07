# URL Shortener Backend

A Go HTTP API for creating and managing links. It uses Gin for HTTP routing and PostgreSQL for persistence through `pgx`.

## Requirements

- Go 1.27 (see `go.mod`)
- PostgreSQL
- `psql` to apply the database schema

## Run locally

Create a PostgreSQL database, set its connection string, then apply the schema and start the API:

```sh
export DATABASE_URL='postgres://user:password@localhost:5432/url_shortener?sslmode=disable'
export HTTP_ADDR=':8080'
export DB_MAX_CONNS='10'

psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f migrations/001_create_links.sql
go run ./cmd/api
```

`DATABASE_URL` is required. `HTTP_ADDR` defaults to `:8080`; `DB_MAX_CONNS` defaults to `10` and must be a positive integer. The application checks the database connection at startup. Do not commit credentials or other secrets.

## HTTP API

All endpoints are rooted at `/links` and use JSON. Link objects have this shape:

```json
{
  "id": "f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "original_url": "https://example.com/page",
  "created_at": "2026-01-01T12:00:00Z",
  "updated_at": "2026-01-01T12:00:00Z"
}
```

| Method | Path | Behavior |
| --- | --- | --- |
| `POST` | `/links` | Create a link. Body: `{"original_url":"https://example.com"}`. Returns `201` and the created link. |
| `GET` | `/links/:id` | Get a link by UUID. Returns `200` and the link. |
| `GET` | `/links` | List links, ordered newest first. Supports `limit` and `offset` query parameters. |
| `PUT` | `/links/:id` | Replace a link's URL. Body: `{"original_url":"https://example.com"}`. Returns `200` and the updated link. |
| `DELETE` | `/links/:id` | Delete a link. Returns `204` with no response body. |

The list endpoint defaults to `limit=20` and `offset=0`. The service caps `limit` at `100`, replaces non-positive limits with `20`, and replaces negative offsets with `0`. Non-integer query values return `400`.

`original_url` must be an absolute URL with an `http` or `https` scheme and a hostname. Request bodies reject unknown fields, malformed or trailing JSON values, and bodies larger than 1 MiB.

Errors are JSON objects with `message` and `status` fields. Validation errors return `400`, missing links return `404`, and unexpected errors return a generic `500` response without exposing internal details. For example:

```json
{"message":"link not found","status":404}
```

## Project layout

```text
cmd/api/                 Application entry point and dependency wiring
internal/config/         Environment-based application configuration
internal/controller/     Gin handlers, routes, and HTTP response mapping
internal/entity/         Link model, validation, and domain errors
internal/repository/      PostgreSQL persistence implementation
internal/service/         Link use cases and repository/service interfaces
migrations/              SQL schema migrations
```

The application is wired in `cmd/api/main.go`: the controller calls the service contract, the service uses its repository contract, and the PostgreSQL repository implements persistence. The service package currently declares both contracts; the controller consumes `service.LinkService` rather than maintaining a duplicate interface.

## Tests and checks

Run the unit and repository tests, and static analysis, with:

```sh
go test ./...
go vet ./...
```

Repository integration tests use PostgreSQL when `DATABASE_URL` is set and skip when it is not. Apply the migration to the target test database before running those tests.