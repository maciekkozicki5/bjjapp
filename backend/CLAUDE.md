# Rolldex — Backend (Go)

## Package Layout

```
backend/
├── cmd/api/main.go       entry point — dependency wiring
├── internal/
│   ├── auth/             register, login, JWT issuance
│   ├── catalog/          positions tree + techniques (read-only, cached)
│   ├── training/         sessions, entries, sparring partners
│   ├── gameplan/         fight-plan builder (A→condition→C chains)
│   ├── config/           env-based config loading
│   ├── database/         pgxpool setup
│   ├── domain/           shared domain structs (no business logic)
│   ├── middleware/        JWT auth middleware
│   └── server/           chi router wiring
└── pkg/
    ├── apperr/           typed errors → HTTP status mapping
    ├── response/         JSON envelope helpers (OK/Created/Error)
    ├── token/            JWT generate & parse (HS256)
    └── cache/            in-memory TTL cache (interface, swappable)
```

## Running

```powershell
# from bjjapp/backend/
go run ./cmd/api
```

Server listens on `:8080` (or `$PORT`). Health check: `GET /health`.

## Architecture: Layered, Interface-Driven

```
HTTP Request
    └─► Handler  (parse, validate, call service, write response)
            └─► Service  (business logic, owns transactions)
                    └─► Repository Interface  (data access contract)
                                └─► pgx Repository  (SQL)
```

Each feature package (`auth`, `catalog`, `training`, `gameplan`) contains:
- `dto.go`        — request/response structs with JSON tags
- `handler.go`    — `Handler` struct, `RegisterRoutes(r chi.Router)`
- `service.go`    — `Service` struct + `ServiceInterface`
- `repository.go` — `Repository` struct + `RepositoryInterface`

Domain structs live in `internal/domain/`, never in feature packages.

## Key Conventions

### Error Handling
```go
// Define errors in pkg/apperr/errors.go
var ErrXxxNotFound = &AppError{Code: "xxx_not_found", Message: "...", Status: 404}

// Wrap with context in service
return fmt.Errorf("service.GetXxx: %w", apperr.ErrXxxNotFound)

// Handler writes error response
response.Error(w, err)   // apperr.HTTPStatus() resolves status code
```

### HTTP Responses
```go
response.OK(w, dto)        // 200 + {"data": dto}
response.Created(w, dto)   // 201 + {"data": dto}
response.NoContent(w)      // 204
response.Error(w, err)     // 4xx/5xx from apperr mapping
```

### Auth Context
```go
// In handler — get authenticated user's ID
claims := middleware.ClaimsFromCtx(r.Context())
userID := claims.UserID   // uuid.UUID
```

### Pagination
```go
type ListResponse[T any] struct {
    Items    []T   `json:"items"`
    Total    int   `json:"total"`
    Page     int   `json:"page"`
    PageSize int   `json:"page_size"`
    HasMore  bool  `json:"has_more"`
}
```

### Adding a New Feature Package
See `/new-feature` command. The checklist:
1. Add domain structs to `internal/domain/`
2. Create `internal/<feature>/` with dto, handler, service, repository
3. Write SQL migration in `schemas/` (next number)
4. Register routes in `internal/server/server.go`
5. Wire dependencies in `cmd/api/main.go`

## Database

- PostgreSQL 16, schemas: `auth`, `catalog`, `training`, `progress`, `gameplan`
- Driver: `pgx/v5` with `pgxpool`
- Migrations: plain SQL files in `../schemas/`, run by `../docker/init.sh` on container init
- Application role: `rolldex_api` (full CRUD except catalog which is read-only)

## Dependencies

| Package | Purpose |
|---------|---------|
| `go-chi/chi/v5` | HTTP router |
| `golang-jwt/jwt/v5` | JWT signing/verification |
| `jackc/pgx/v5` | PostgreSQL driver + pool |
| `google/uuid` | UUID generation |
| `joho/godotenv` | .env loading |
| `golang.org/x/crypto` | bcrypt password hashing |

## Custom Commands

| Command | Description |
|---------|-------------|
| `/new-feature <name>` | Scaffold complete feature package |
| `/add-migration <name>` | Create next numbered SQL migration |
| `/add-endpoint <feature> <method> <path>` | Add endpoint to existing feature |
