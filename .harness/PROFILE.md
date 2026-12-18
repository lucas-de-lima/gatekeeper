# Project Profile — gatekeeper

- **Status:** `CONFIRMED` (approved by Lucas on 2026-12-18)
- **Repository:** `gatekeeper` (`workspace_kind: managed_target`)
- **Product Summary:** B2B Multi-tenant SaaS backend for residential and commercial concierge package management ("Segurança do registro em papel, velocidade do digital").
- **Docs Source of Truth:**
  - `docs/Gatekeeper - Product Scope & Defini.md`
  - `docs/Gatekeeper - Architectural Blueprin.md`
  - `docs/Gatekeeper - Engineering Standards.md`
  - `docs/Gatekeeper - Database Schema.md`
  - `docs/Gatekeeper - MVP Backlog & Roadmap.md`

## Confirmed Stack & Tooling

- **Language:** Go 1.23+
- **HTTP Router:** `go-chi/chi`
- **Database:** PostgreSQL 16+ (Single Database, Shared Schema, Row-Level Separation by `tenant_id`)
- **Postgres Driver & Queries:** `jackc/pgx/v5` (`pgxpool`) + `sqlc` (type-safe SQL)
- **Migrations:** `golang-migrate`
- **IDs:** UUID v7 generated in Go via `google/uuid` (`uuid.NewV7()`)
- **Auth & Security:** `bcrypt` for password hashing; `golang-jwt/jwt/v5` (HS256, no refresh token in MVP)
- **Logging & Config:** `log/slog` (JSON in prod with `tenant_id` and `request_id`; text in dev) + `godotenv`
- **Linter & Task Runner:** `golangci-lint` (strict) and `Makefile`
- **Containerized Dev/CI Tooling (`CONFIRMED`):** `sqlc`, `golang-migrate`, and `golangci-lint` run via Docker in `Makefile` (local host has `go`, `node`, and `docker` installed).

## Conventions

- **Style:** Uber Go Style Guide + Effective Go; error wrapping (`%w`); sentinel errors; consumer-side interfaces.
- **Testing:** Table Driven Tests; unit tests mandatory for `usecase` and helpers; integration tests for `repository` (Dockerized Postgres) and `handler`.
- **Git & Commits:** `main`, `develop`, `feat/*`, `fix/*`; Conventional Commits (`feat:`, `fix:`, `chore:`, `docs:`, `refactor:`).

## Harness Providers Status

- `ai-memory`: Active (`memory_status` verified; auxiliary episodic memory alongside canonical `.harness/` files).
- `ecc` & `matt-pocock`: 17 curated `SKILL.md` files installed in `.harness/skills/curated/`.
- `codegraph` & `graphify`: **Deferred** until Go source code exists (post-`US-01`).
- `opentelemetry` / `phoenix`: Configured in `.harness/runner.mjs` with local fallback trace artifacts when Phoenix (`127.0.0.1:6006`) is offline.
- `harness2`, `omniroute`, `spec-kit`, `anthropic-publications`: Opt-in in `providers.snapshot.json`, not active for this target yet.
