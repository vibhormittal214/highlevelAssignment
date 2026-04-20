# BankFlow Backend Makefile
# Run from: highlevelAssign/backend/

ifeq ($(OS),Windows_NT)
    DOCKER_COMPOSE := docker compose
else
    DOCKER_COMPOSE := $(shell \
        docker compose version > /dev/null 2>&1 && echo "docker compose" || echo "docker-compose")
endif

.PHONY: run build test tidy lint docker-build migrate-reset

## run: Run the backend server locally
run:
	go run ./cmd/server

## build: Compile binary to bin/server
build:
	go build -o bin/server ./cmd/server

## test: Run tests with race detector
test:
	go test ./... -v -race

## tidy: Tidy go.mod and go.sum
tidy:
	go mod tidy

## lint: Run golangci-lint (must be installed separately)
lint:
	golangci-lint run ./...

## docker-build: Build only the backend Docker image
docker-build:
	cd .. && $(DOCKER_COMPOSE) build backend

## migrate-reset: Destroy the pgdata volume (all DB data lost)
migrate-reset:
	@echo "Resetting database (removes pgdata volume)..."
	cd .. && $(DOCKER_COMPOSE) down -v
	@echo "Run 'make docker-build' or 'cd .. && make up' to reinitialize."
