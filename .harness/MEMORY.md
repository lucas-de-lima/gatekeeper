# Project Memory — gatekeeper

## Onboarding Status

- `onboarding_status`: `completed`
- `work_mode`: `ready`
- `PROFILE.md` and `ARCHITECTURE.md` promoted to `CONFIRMED` on 2026-12-18 following owner approval by Lucas.

## Confirmed Baseline Summary

- **Product:** B2B Multi-tenant SaaS backend for concierge package management (`tenants`, `users`, `units`, `residents`, `orders`).
- **Stack:** Go 1.23+, `go-chi/chi`, PostgreSQL 16+, `jackc/pgx/v5`, `sqlc`, `golang-migrate`, `google/uuid` (UUID v7), `bcrypt`, `golang-jwt/jwt/v5` (HS256, no refresh token in MVP), `log/slog`, `godotenv`.
- **Architecture:** Horizontal Clean Architecture (`cmd/api`, `internal/entity`, `internal/usecase`, `internal/infra/{web,repository,service}`), consumer-side repository interfaces over `sqlc` (no generic `BaseRepository`), `WHERE tenant_id = $1` row-level isolation.
- **MVP Auth & Bootstrap:** Globally unique `users.email` in MVP (re-evaluate tenant slug/ID on login if needed later); first `Tenant` + `Admin` created via SQL seed / admin CLI.
- **Tooling:** `sqlc`, `golang-migrate`, and `golangci-lint` executed via Docker in `Makefile`.
- **Notifications:** `Notifier` adapter (`LogNotifier` + configurable mock/webhook `WhatsAppAdapter` in MVP; real provider deferred to Épico 05).
- **Deferred Providers:** `codegraph` and `graphify` deferred until Go source code is created in `US-01`.

## Delivered Stories

- **US-01 (Setup do Projeto e Arquitetura Base) — `completed` (2026-12-18):**
  - `go.mod` (`github.com/lucas-de-lima/gatekeeper`, `go 1.23`), Clean Arch folders (`cmd/api`, `internal/entity`, `internal/usecase`, `internal/infra/{web,repository,service}`), `internal/entity/errors.go` + `errors_test.go`, `Makefile` (`run`, `build`, `test`, `lint` via Docker `golangci-lint:v1.64.8`), `.golangci.yml`.
  - Windows host note: `go test -race` requires CGO/gcc, so local `Makefile` and `.harness/runner.mjs` use `go test -v -count=1 ./...` (`-race` reserved for Linux/CGO CI).
  - Verified by `run-2026-12-18T05-50-25-949Z` (`status: completed`, OTel `HTTP 200`) and independent `review-specialist` (`approved`, 0 blocking findings).

- **US-02 (Infraestrutura de Dados e Docker) — `completed` (2026-12-23):**
  - `docker-compose.yml` (`postgres:16-alpine`, `pg_isready` healthcheck, named volume `postgres_data`), `migrations/000001_init_tenants_and_users.{up,down}.sql` (UUID PKs generated in Go, globally unique `users.email`, `CHECK` constraints, `created_at`/`updated_at`, `deleted_at` on `users`), `sqlc.yaml` (`pgx/v5`, `emit_empty_slices: true`), queries in `internal/infra/repository/queries/`, generated `internal/infra/repository/db/`.
  - `Makefile` extended with Dockerized `up`, `down`, `migrate-up`, `migrate-down`, `sqlc` targets (`migrate/migrate:v4.18.2`, `sqlc/sqlc:1.27.0`).
  - `go.mod` updated with `github.com/jackc/pgx/v5` and `github.com/google/uuid` (Go directive bumped to `1.25.0` by `pgx/v5`).
  - Verified by `run-2026-12-23T00-36-59-509Z` (`status: completed`) and independent `review-specialist` (`approved`, 0 blocking findings).

- **US-03 (Logging e Configuração) — `completed` (2026-12-23):**
  - `go.mod` / `go.sum`: added `github.com/joho/godotenv v1.5.1`.
  - `internal/infra/config/config.go` + `config_test.go`: `Load()` with optional `.env` loading, defaults (`APP_ENV=development`, `HTTP_PORT=8080`, `LOG_LEVEL=info`), validation (`DATABASE_URL` required, `HTTP_PORT` `1..65535`, `LOG_LEVEL` case-insensitive).
  - `internal/infra/logger/logger.go` + `logger_test.go`: `New(env, level, w)` (`TextHandler` in `development`, `JSONHandler` otherwise), typed context helpers (`WithRequestID`, `RequestIDFromContext`, `WithTenantID`, `TenantIDFromContext`).
  - `internal/infra/web/middleware/logging.go` + `logging_test.go`: `RequestLogger` middleware with `responseWriter` wrapper (default `200`, duplicate `WriteHeader` guard, `Unwrap()`), logs `method`, `path` (no `RawQuery`/`Authorization`/`Cookie`), `status`, `latency_ms`, optional `request_id`/`tenant_id`; levels by status code.
  - `cmd/api/main.go` and `.env.example` wired with non-secret defaults.
  - Verified by `run-2026-12-23T01-24-06-194Z` (`status: completed`) and independent `review-specialist` (`approved`, 0 blocking findings).

- **US-04 (Login e Autenticação JWT) — `completed` (2026-12-23):**
  - `go.mod` / `go.sum`: added `golang.org/x/crypto`, `github.com/golang-jwt/jwt/v5`, `github.com/go-chi/chi/v5` (Go directive bumped to `1.26.0` by transitive deps).
  - `internal/entity/user.go`: `User` struct (`PasswordHash` tagged `json:"-"`).
  - `internal/infra/config/config.go` + `config_test.go` + `.env.example`: required `JWT_SECRET` (min 32 bytes), `JWT_TTL` (default `24h`, strictly `> 0`).
  - `internal/infra/service/`: `bcrypt_hasher.go` (`Hash`, `Compare`, `DummyHash`), `jwt_token_generator.go` (HS256 `Generate` + `Parse` enforcing `WithValidMethods(HS256)`).
  - `internal/usecase/authenticate_user.go` + `_test.go`: consumer-side interfaces, email normalization, dummy bcrypt compare on `ErrNotFound`, active check, safe `UserSummary` output.
  - `internal/infra/repository/user_repository.go`: wraps `*db.Queries.GetUserByEmail` (`deleted_at IS NULL`), maps `pgx.ErrNoRows` -> `entity.ErrNotFound`.
  - `internal/infra/web/handler/auth_handler.go` + `_test.go`: `POST /api/v1/login` (`http.MaxBytesReader` 1 MiB, `DisallowUnknownFields`, generic `401`).
  - `cmd/api/main.go`: minimal wiring (`pgxpool` ping, `chi` router with `RequestID` + `RequestLogger` + `POST /api/v1/login`, server timeouts, graceful shutdown).
  - Verified by `run-2026-12-23T01-36-41-747Z` (`status: completed`) and independent `review-specialist` (`approved`, 0 blocking findings).

- **Harness 1.5.1 Upgrade & Phase 0 (Hardening + `identities`/`memberships` + `/healthz`) — `completed` (2026-12-28):**
  - `migrations/000001_init_tenants_and_users.{up,down}.sql`: replaced `users` with `identities` (partial unique index on `LOWER(email) WHERE deleted_at IS NULL`) and `memberships` (partial unique index on `(identity_id, tenant_id) WHERE deleted_at IS NULL`).
  - Hardened `bcrypt_hasher.go` (`NewBcryptHasher() (*BcryptHasher, error)`), `authenticate_user.go` (dummy compare on `!user.Active` and `tenant.Status != "ACTIVE"`), `auth_handler.go` (16 KiB body limit, `Cache-Control: no-store`, `Pragma: no-cache`), and `cmd/api/main.go` (`chimw.Recoverer`, `GET /healthz` with 2s ping timeout).
  - Commit `e01ec3f` (`run-2026-12-28T03-18-40-219Z`).

- **US-05 (Middleware de Tenant Context) — `completed` (2026-12-28):**
  - `internal/infra/web/middleware/auth.go` + `auth_test.go`: `RequireAuth` (fail-closed `401`, injects `tenant_id`, `user_id`, `role` into context) and `RequireRole` (`403`).
  - Commit `a31408a` (`run-2026-12-28T03-19-51-346Z`).

- **US-06 (Gestão de Usuários — Backoffice Admin) — `completed` (2026-12-28):**
  - `internal/usecase/create_user.go` + `_test.go`, `internal/infra/repository/user_repository.go` (transactional `Create` + `ListByTenant`), `internal/infra/web/handler/user_handler.go` + `_test.go` (`POST/GET /api/v1/users`, `ADMIN` only).
  - Commit `3f4859e` (`run-2026-12-28T03-21-09-780Z`).

- **US-07 & US-08 (Unidades & Moradores) — `completed` (2026-12-28):**
  - `migrations/000002_init_units_and_residents.{up,down}.sql`, `sqlc` queries, pure entities, usecases, repositories, and handlers (`POST/GET /api/v1/units`, `POST/GET /api/v1/residents`).
  - Commit `e4a662d` (`run-2026-12-28T03-23-16-850Z`).

- **US-09, US-10, US-13 & US-14 (Orders Lifecycle & History Filter) — `completed` (2026-12-28):**
  - `migrations/000003_init_orders.{up,down}.sql`, `sqlc` queries (with optional `status`, `unit_id`, `start_date`, `end_date`), `RegisterOrder`, `ListOrders`, `DeliverOrder`, and HTTP handlers (`POST/GET /api/v1/orders`, `POST /api/v1/orders/{id}/deliver`).
  - Commit `73146ce` (`run-2026-12-28T03-25-04-850Z`).

- **US-11 & US-12 (Notifier Adapter & WhatsAppAdapter MVP) — `completed` (2026-12-28):**
  - `internal/entity/notifier.go`, `internal/infra/service/log_notifier.go` + `_test.go`, `internal/infra/service/whatsapp_adapter.go` + `_test.go`, wired into `RegisterOrder` in `cmd/api/main.go`.
  - Commit `e50def7` (`run-2026-12-28T03-26-03-191Z`).

## Verification & Quality Gates (2026-12-28)

- **`go test -race -count=1 ./...` (Docker `golang:1.26`):** PASS (0 data races, exit code `0`).
- **Independent Review (`review-specialist`):** `approved`, 0 blocking findings (4 non-blocking recommendations noted below).
- **E2E Infra:** `docker-compose.e2e.yml` (`postgres:16-alpine`, `tmpfs`, port `5433`, no hardcoded `container_name`) and `Makefile` targets `test-race` / `test-e2e` added (commit `e6cba62`).

## Next Steps

1. Write the black-box `//go:build e2e` test suite against `make test-e2e` (isolated 2-tenant fixtures, migrations up/down, `POST /api/v1/login`, units/residents, orders check-in/list/deliver, mock WhatsApp webhook, cross-tenant isolation checks, and redacted artifacts).
2. Address the 4 non-blocking recommendations from `review-specialist`:
   - Add a `userResponse` DTO in `internal/infra/web/handler/user_handler.go` (`List`) instead of encoding `[]entity.User` directly.
   - Validate `webhookURL` scheme (`http`/`https`) and host in `internal/infra/service/whatsapp_adapter.go`, and log notifier errors in `usecase/order.go`.
   - Enforce bcrypt's 72-byte upper bound in `internal/usecase/create_user.go`.
   - Validate `status` query parameter against an explicit allowlist (`PENDING`, `DELIVERED`, `CANCELED`) in `ListOrders`.
3. Implement post-login tenant selection/switching endpoint (`switch-tenant` / `select-tenant`) with short-lived `purpose: "tenant_selection"` token when a user belongs to multiple memberships.
