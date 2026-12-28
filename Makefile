.PHONY: run build test lint up down migrate-up migrate-down sqlc

DB_URL ?= postgres://$(or $(DB_USER),gatekeeper):$(or $(DB_PASSWORD),gatekeeper)@host.docker.internal:$(or $(DB_PORT),5432)/$(or $(DB_NAME),gatekeeper)?sslmode=disable

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test -v -count=1 ./...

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
