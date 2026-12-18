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
