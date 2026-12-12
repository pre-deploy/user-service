# sync-service — Project Summary for LLM Context

## 1. Overview & Concept
`sync-service` (`github.com/pre-deploy/sync-service`) is a Go microservice for managing a user base. It follows a clean, layered architecture (Transport -> Domain -> Storage) with strong emphasis on **code generation** (OpenAPI -> HTTP server/DTOs, SQL -> type-safe Go queries, and struct-to-struct converters) and **explicit dependency inversion** via Go interfaces.

The service is designed as a production-ready microservice template:
- Graceful shutdown with `signal.NotifyContext` and `golang.org/x/sync/errgroup` (`Runner` interface).
- Structured JSON logging (`log/slog`).
- Containerized distroless builds via `ko`.
- Automated semantic versioning / releases via `release-please`.

---

## 2. Tech Stack & Tooling

- **Language:** Go `1.26.8`
- **Database:** PostgreSQL (driver: `github.com/jackc/pgx/v5` + `pgxpool`)
- **SQL Codegen:** `sqlc` (`sqlc.yaml` -> `internal/storage/postgres/db/`)
- **DB Migrations:** `Atlas` (`atlas.hcl`, `migrations/`)
- **HTTP / API:**
  - Standard library `net/http` (`http.ServeMux` with Go 1.22+ method+path routing).
  - OpenAPI 3.0.3 (`api/v1/openapi-v1.0.0.yaml`, `api/latest.yaml`).
  - `oapi-codegen/v2` (`std-http-server`, `strict-server`, `embedded-spec`).
- **Object Mapping:** `goverter` (`go:generate` directives in `converter.go` files).
- **Configuration:** `github.com/caarlos0/env/v11` (environment variables with prefixes `DB_` and `HTTP_`).
- **Build & Release:** `Makefile`, `ko` (`.ko.yaml`, `gcr.io/distroless/static:nonroot`), `release-please`.

---

## 3. Project Structure

```text
sync-service/
├── api/
│   ├── latest.yaml                 # Latest OpenAPI 3.0.3 spec
│   └── v1/openapi-v1.0.0.yaml      # Versioned OpenAPI spec
├── cmd/app/
│   └── main.go                     # Entrypoint, DI wiring, Runner lifecycle
├── doc/                            # Documentation (this file)
├── internal/
│   ├── api/rest/                   # oapi-codegen config & generated server/DTOs (api.gen.go)
│   ├── config/                     # Env config loader (DB_*, HTTP_*)
│   ├── domain/                     # Core business logic, models, repository/storage interfaces, errors
│   ├── storage/postgres/           # PostgresStorage implementation, Atlas config, SQL queries, sqlc output, goverter
│   └── transport/http/             # HTTP server, router, middleware, handlers, error mapping, goverter
├── migrations/                     # Atlas SQL migration files & atlas.sum
├── .ko.yaml                        # ko container build config
├── Makefile                        # Build, codegen, and migration commands
├── release-please-config.json      # Release automation config
└── sqlc.yaml                       # sqlc configuration
```

---

## 4. Architecture & Implementation Details

### Domain Layer (`internal/domain/`)
- **Models (`models.go`):** `User` struct (`ID`, `Username`, `Email`, `Phone`, `Friends`, `CreatedAt`).
- **Interfaces (`storage.go`, `userrepository.go`, `otherrepository.go`):**
  - `Storage` embeds `UserRepository`, `OtherRepository`, `ExecTx(ctx, func(Storage) error) error`, and `Close()`.
- **Service (`userservice.go`):** `UserService` depends on `domain.Storage` and implements:
  - `CreateUser(ctx, name)` (validates `len(name) >= 2`)
  - `GetByID(ctx, id)` (validates `id >= 1`)
  - `ListUsersByCursor(ctx, id)` (validates `id >= 0`)
- **Errors (`errors.go`):** Sentinel errors `ErrNotFound`, `ErrInvalidUserName`, `ErrInvalidInput`, `ErrAlreadyExists`.

### Storage Layer (`internal/storage/postgres/`)
- **`PostgresStorage` (`postgres.go`):** Wraps `*pgxpool.Pool` and `*db.Queries`, implements `domain.Storage` (including `ExecTx` via `pgx` transactions and `s.q.WithTx(tx)`).
- **`userrepository.go`:** Implements `CreateUser` (maps PG unique violation `23505` to `domain.ErrAlreadyExists`), `GetUserByID` (maps `pgx.ErrNoRows` to `domain.ErrNotFound`), and `ListUsersByCursor`.
- **Schema & Queries:**
  - `schema.sql` / `migrations/20261203191619_default.sql`: `users` table (`id`, `username`, `email`, `phone`, `deleted`, `undeleted`, `reundeleted`, `created_at`).
  - `queries/queries.sql`: `CreateUser :one`, `GetUserByID :one`, `ListUsersByCursor :many` (`WHERE id > $1 AND id < ($1 + 25) ORDER BY id ASC LIMIT 25`).
- **Converter (`converter.go`):** Uses `goverter` to map `db.User` <-> `domain.User` (with `pgtype.Text` <-> `string` helpers).

### Transport Layer (`internal/transport/http/`)
- **Server (`server.go`):** Wraps `http.Server` with timeouts (`ReadHeaderTimeout: 5s`, `Read/WriteTimeout: 15s`, `IdleTimeout: 60s`) and implements `Runner.Run(ctx)` for graceful shutdown.
- **Router (`router.go`):** Uses `http.ServeMux`, registers `GET /healthz`, delegates to `RouteRegistrar`s, and wraps with `recoveryMiddleware` and `loggingMiddleware`.
- **Handlers (`handlers/user.go`, `handlers/errors.go`, `handlers/converter.go`):**
  - `UserHandler` implements `api.StrictServerInterface` mounted at `/api/v1`.
  - Depends on a local `UserService` interface (for decoupling/mocking).
  - `toErrorResponse` maps domain sentinel errors to HTTP status codes (`400`, `404`, `409`, `500`) and `api.ErrorResponse`.
  - Uses `goverter` to map `domain.User` <-> `restapi.User`.

### Entrypoint (`cmd/app/main.go`)
- Sets up `slog` JSON logger (currently `slog.LevelWarn`).
- Loads env config, connects to Postgres with a 5s timeout, wires `UserService` -> `UserHandler` -> `Router` -> `Server`.
- Runs all `Runner`s via `errgroup.WithContext`.

---

## 5. Development Stage & Notable Observations

**Maturity Level:** **Early / MVP (Foundational Skeleton)**
The core architecture, codegen pipelines, and CRUD vertical slice for `User` (`CreateUser`, `GetUser`, `ListUsers`) are in place, but several areas are incomplete or need alignment:

1. **No Tests:** There are currently no unit or integration `*_test.go` files in the repository.
2. **Schema vs. Domain vs. API Drift:**
   - `schema.sql` has `deleted`, `undeleted`, `reundeleted` columns (likely from migration experiments), while `domain.User` has `Friends` (ignored in storage converter) and `api.User` only exposes `id` and `name`.
3. **Pagination / Offset Quirk:**
   - OpenAPI specifies `offset` (default `0`), `queries.sql` implements cursor-based filtering (`id > $1 AND id < ($1 + 25)`), and `UserHandler.ListUsers` defaults `offset` to `25` when omitted.
4. **Logging Level:**
   - `main.go` sets `slog.LevelWarn`, which suppresses `slog.Info` and `slog.Debug` logs in `server.go` and `router.go` (e.g., startup, request logs).
5. **Error Handling Inconsistency:**
   - `GetUser` returns `nil, err` for non-`ErrNotFound` errors (handled by `ResponseErrorHandlerFunc`), whereas `CreateUser` and `ListUsers` pass all errors through `toErrorResponse`.
6. **Build Tag:**
   - Several files use `//go:build !goverter` to prevent `goverter` from failing on generated/un-generated code during `go generate`.
