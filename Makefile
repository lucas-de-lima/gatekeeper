.PHONY: run build test lint

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test -v -count=1 ./...

lint:
	docker run --rm -v "$(CURDIR):/app" -w /app golangci/golangci-lint:v1.64.8 golangci-lint run ./...
