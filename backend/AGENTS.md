# AI Agent Guide

This document defines repository-specific guidance for changes to `backend/`.

## Project Overview

This directory is a Go HTTP backend template for the ixu monorepo. It is currently a platform/library scaffold: application code is not implemented in `cmd/main.go`, and `core/`, `adapters/`, and `db/` do not yet contain domain or database implementations.

- Module: `backend`
- Go version: `1.27.5`
- HTTP: standard library `net/http` and `http.ServeMux`
- JSON: `encoding/json/v2` plus `github.com/go-playground/validator/v10` for validation
- Database: PostgreSQL via `pgx/v5` and `github.com/uptrace/bun` (no code generation)
- Migrations: Tern (`db/migrations`)
- Logging: structured `log/slog`
- Testing: standard `testing` with `github.com/stretchr/testify`
- Task runner: `just`

## Repository Layout

```text
backend/
├── cmd/
│   └── main.go              # Application entry point/composition root
├── core/                    # Reserved for domain models, ports, and use cases
├── adapters/                # Reserved for driving and driven adapters
│   └── pgsql/               # Bun models and PostgreSQL repositories
├── db/
│   ├── migrations/          # Tern SQL migrations
│   └── testdata/            # Database test fixtures, if/when database support is added
├── platform/
│   ├── logger/              # slog configuration and request-context logger helpers
│   ├── router/              # ServeMux wrapper, JSON binding, response helpers, error envelope
│   ├── router/middleware/   # Access log, client IP, CORS, panic recovery, request ID, timeout
│   ├── server/              # Default server, router stack, and HTTP timeouts
│   └── terrors/             # Typed application errors and HTTP mappings
├── resources/               # Reserved runtime resources/configuration
├── Dockerfile
├── justfile
├── mise.toml
└── go.mod
```

## Architectural Rules

1. Keep `platform/` domain-agnostic. It must not import packages from `core/` or `adapters/`.
2. Keep `core/` independent of concrete infrastructure and adapter implementations.
3. `adapters/` may implement infrastructure and translation details, while importing only the ports and domain types they require.
4. `cmd/main.go` should remain the composition root once application dependencies exist. Do not place domain logic there.
5. Preserve package paths under `backend/`; do not introduce a third-party router abstraction. Database access uses Bun (`github.com/uptrace/bun`) with struct models and Go query methods, not generated code.

## Coding Conventions

### HTTP and Routing

- Use the existing `platform/router` API rather than replacing it with a separate router abstraction.
- Register routes through `Router.Handle`, `Router.HandleFunc`, or the method helpers (`Get`, `Post`, `Put`, `Patch`, `Delete`, `Head`, `Options`).
- Method patterns use the Go 1.22+ ServeMux form, for example `GET /users/{id}`.
- Register global middleware with `router.New(...)`.
- Register route-specific middleware in the route's trailing middleware arguments.
- Use `router.BindAndValidate` for strict JSON request decoding and validation. It enforces JSON Content-Type, unknown-field rejection, a 1 MiB default limit, and a single trailing-JSON-value check.
- Use `router.WriteJSON` and `router.WriteError` for consistent responses.
- Do not log or return raw internal errors to HTTP clients.

### Validation and Errors

- Add validation constraints to request structs with `validate` tags.
- Keep machine-readable codes in `platform/terrors`.
- Use typed terrors when constructing known 4xx/5xx outcomes.
- For 500-class errors, keep HTTP messages generic and retain detailed causes only in logs or wrapped errors.
- Preserve `Terror` wrapping and `errors.Is`/`errors.As` behavior.
- Add HTTP status and response-code mappings in `platform/terrors/http.go` when introducing a new error code.

### Middleware and Security

- CORS origin allow-lists must be explicit. Do not enable `*` with credentials.
- `ClientIPFromHeader` is safe only behind a trusted proxy that strips and overwrites the configured header.
- Request handlers should honor `r.Context().Done()`; timeout middleware cannot forcibly stop blocked code.
- Do not place secrets or credentials in request IDs, URLs, query parameters, logs, or source control.
- The panic recovery middleware should remain the last defense, not a substitute for input validation.

### Dependency Injection

- Pass dependencies through constructors.
- Keep interfaces small and owned by the consuming package.
- Keep infrastructure concerns out of `core/` and out of pure platform helpers.

### Idiomatic Go

- Follow standard Go formatting and naming conventions.
- Use `gofmt` and the existing golangci-lint configuration.
- Prefer explicit context propagation and `error` wrapping.
- Keep public APIs documented, especially exported types and functions.
- Avoid unrelated changes and preserve existing behavior unless the task explicitly requires a change.

## Testing Strategy

- Add focused tests beside the package they cover.
- Use `httptest` for HTTP handlers and middleware.
- Use standard table-style subtests only when they improve clarity and edge-case coverage.
- Test success paths, malformed input, status codes, response envelopes, cancellation, and recovery behavior.
- Run targeted tests during development:

```bash
cd backend
go test ./platform/router/...
go test ./platform/server/...
```

- Run the complete backend suite:

```bash
cd backend
just test
```

This executes `go test -v -race -count=1 ./...`.

## Validation Commands

From the repository root:

```bash
cd backend
just test
just lint
just build
```

From the backend directory, direct equivalents are also valid:

```bash
go test -race -count=1 ./...
go vet ./...
gofmt -w <changed-go-files>
```

`just lint` uses golangci-lint and may apply fixes; review any resulting diff before completing the task.

## Task Execution

Before a change:

1. Read this file and `README.md`.
2. Search for existing helpers and tests before adding equivalent logic.
3. Identify all affected packages and update their focused tests.
4. Preserve the current package boundaries and public API unless a change is required.

Before completion:

1. Run formatting and the smallest relevant test suite.
2. Run `just test` or `go test -race -count=1 ./...` for backend-wide changes.
3. Run `go vet ./...` when practical.
4. Report any test or lint tooling that is unavailable.
