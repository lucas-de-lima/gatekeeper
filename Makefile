.PHONY: run build test test-race test-e2e lint up down migrate-up migrate-down sqlc

DB_URL ?= postgres://$(or $(DB_USER),gatekeeper):$(or $(DB_PASSWORD),gatekeeper)@host.docker.internal:$(or $(DB_PORT),5432)/$(or $(DB_NAME),gatekeeper)?sslmode=disable

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test -v -count=1 ./...

test-race:
	docker run --rm -v "$(CURDIR):/src" -w /src golang:1.26 go test -race -count=1 ./...

test-e2e:
	docker compose -p gatekeeper-e2e -f docker-compose.e2e.yml up -d --wait
	docker run --rm -v "$(CURDIR)/migrations:/migrations" migrate/migrate:v4.18.2 -path=/migrations -database "postgres://gatekeeper:gatekeeper@host.docker.internal:5433/gatekeeper_e2e?sslmode=disable" up
	go test -tags=e2e -v -count=1 ./...
	docker compose -p gatekeeper-e2e -f docker-compose.e2e.yml down -v

lint:
	docker run --rm -v "$(CURDIR):/app" -w /app golangci/golangci-lint:v1.64.8 golangci-lint run ./...

up:
	docker compose up -d

down:
	docker compose down

migrate-up:
	docker run --rm -v "$(CURDIR)/migrations:/migrations" migrate/migrate:v4.18.2 -path=/migrations -database "$(DB_URL)" up

migrate-down:
	docker run --rm -v "$(CURDIR)/migrations:/migrations" migrate/migrate:v4.18.2 -path=/migrations -database "$(DB_URL)" down 1

sqlc:
	docker run --rm -v "$(CURDIR):/src" -w /src sqlc/sqlc:1.27.0 generate
