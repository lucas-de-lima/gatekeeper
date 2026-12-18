# Architecture Baseline — gatekeeper

- **Status:** `CONFIRMED` (approved by Lucas on 2026-12-18)
- **Architecture Style:** Modular Monolith (single Go binary)
- **Design Pattern:** Clean Architecture (strict `External -> Internal` dependency rule)

## Layer Layout (MVP Confirmed)

```text
cmd/api/                  # Entrypoint (main.go), env config, DI wiring, HTTP server
internal/
  entity/                 # Pure domain structs, invariants, sentinel errors (no JSON/DB tags)
  usecase/                # Application business rules + consumer-side repository/service interfaces
  infra/
    web/                  # Chi HTTP handlers, middlewares (RequestID, Logging, Tenant/JWT), DTOs
    repository/           # sqlc generated code & concrete PostgreSQL implementations (pgx/v5)
    service/              # External adapters (LogNotifier, WhatsAppAdapter)
```

## Confirmed Architectural Decisions

1. **Horizontal Clean Architecture Folders in MVP (`CONFIRMED`):** Use `cmd/api`, `internal/entity`, `internal/usecase`, `internal/infra/{web,repository,service}` per `US-01`, keeping strict dependency direction `infra -> usecase -> entity`.
2. **No Generic `BaseRepository` (`CONFIRMED`):** Dispense with Go Generics `BaseRepository`; define explicit consumer-side repository interfaces in `internal/usecase` implemented directly over `sqlc` queries.
3. **Multi-Tenancy & Login Resolution (`CONFIRMED` for MVP):**
   - All business tables (`users`, `units`, `residents`, `orders`) carry `tenant_id (UUID)` and every `sqlc` query enforces `WHERE tenant_id = $1`.
   - Authenticated requests pass through JWT middleware (`golang-jwt/jwt/v5`), which injects `tenant_id`, `user_id`, and `role` into `context.Context`.
   - For MVP, `users.email` is **globally unique** so `POST /api/v1/login` requires only `email` + `password`. (Re-evaluate with `architecture-specialist` to add `tenant_id`/slug to login if multi-tenant email reuse becomes necessary.)
   - First `Tenant` + `Admin` are provisioned via **SQL seed / admin CLI** in the MVP.
4. **PostgreSQL Driver & UUID v7 (`CONFIRMED`):** Use `jackc/pgx/v5` (`pgxpool`) and generate UUID v7 in Go via `google/uuid` (`uuid.NewV7()`), since PostgreSQL 16 lacks native `uuidv7()`.
5. **Password Hashing & Session (`CONFIRMED`):** Use `bcrypt` for password hashing and `golang-jwt/jwt/v5` (HS256 access tokens, no refresh token in MVP).
6. **Database Schema Audit & Soft Delete Baseline (`CONFIRMED`):** Apply `created_at` and `updated_at` to all tables (`tenants`, `users`, `units`, `residents`, `orders`) and `deleted_at` to `users` and `residents` (`orders` are never deleted, only `CANCELED`).
7. **Notifications Adapter (`CONFIRMED`):** Define `Notifier` interface; dispatch asynchronously without blocking `RegisterOrder` (error-logged fallback). MVP starts with `LogNotifier` + configurable mock/webhook `WhatsAppAdapter` (real provider selection deferred to Épico 05).
