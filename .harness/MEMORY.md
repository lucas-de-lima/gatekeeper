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
