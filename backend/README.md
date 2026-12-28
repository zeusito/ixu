# ixu Backend

The Go backend template for the ixu monorepo.

## Status

The backend currently provides reusable platform infrastructure:

- A `net/http` and `http.ServeMux`-based router
- JSON decoding and struct validation
- Standardized JSON error responses and typed application errors
- Request IDs, access logging, panic recovery, request deadlines, and CORS middleware
- Configurable HTTP server timeouts
- PostgreSQL access via pgx and Bun, with Tern migrations
- Unit and integration-style package tests

`cmd/main.go` does not yet wire a database connection or domain handlers into the application. `core/` is reserved for future domain implementations, and `adapters/pgsql/` holds the Bun models and repositories.

## Requirements

- Go 1.27.5 or the toolchain selected by `mise.toml`
- `just`
- Optional: `golangci-lint`
- Optional: Docker for building the container image

The repository pins Go tooling through `mise.toml`; local tool versions can be managed with `mise`.

## Commands

Run commands from `backend/`.

```bash
# List available recipes
just

# Run all tests with the race detector
just test

# Run golangci-lint
just lint

# Build ./out/ixu
just build

# Remove the build output
just clean
```

Direct Go commands are also supported:

```bash
go test -race -count=1 ./...
go vet ./...
gofmt -w <changed-go-files>
```

## Running

There is no runnable application yet because `cmd/main.go` is empty. The intended build is:

```bash
go build -o ./out/ixu ./cmd
```

Once application startup is implemented, `cmd/main.go` should construct the default server with `platform/server.NewDefaultServer`, register application routes, and handle graceful shutdown.

## Docker

Build the container image from the backend directory:

```bash
docker build -t ixu-backend .
```

The Dockerfile uses a multi-stage Go build and runs the resulting binary as the distroless `nonroot` user. The container currently cannot serve application requests until `cmd/main.go` starts and serves the HTTP server.

## Project Conventions

- Keep platform infrastructure independent of domain and adapter packages.
- Use the existing router and middleware packages instead of introducing a parallel framework.
- Use typed `platform/terrors` values for HTTP and application errors.
- Keep internal error details out of HTTP responses.
- Add package-level tests for routing, binding, middleware, server configuration, and typed errors.
- Follow the architecture and coding guidance in [AGENTS.md](AGENTS.md).
