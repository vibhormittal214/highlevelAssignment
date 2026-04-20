# BankFlow — Root Makefile
# Works on: Linux, macOS, Windows (Git Bash / WSL / MSYS2)
# Windows CMD is NOT supported — use Git Bash or WSL on Windows.
#
# Quick start:
#   make install    ← install all dependencies (Go + Node)
#   make setup      ← install deps + copy .env.example → .env
#   make up         ← docker-compose up --build
#   make down       ← stop containers
#   make logs       ← tail all container logs

# ── OS Detection ────────────────────────────────────────────────────────────
ifeq ($(OS),Windows_NT)
    DETECTED_OS := Windows
    # On Windows use Docker Compose v2 plugin syntax; fall back to v1
    DOCKER_COMPOSE := docker compose
    # cp equivalent on Windows Git Bash is still cp
    CP := cp
    # Path separator
    SEP := /
else
    DETECTED_OS := $(shell uname -s)
    DOCKER_COMPOSE := $(shell \
        docker compose version > /dev/null 2>&1 && echo "docker compose" || echo "docker-compose")
    CP := cp
    SEP := /
endif

# ── Phony Targets ───────────────────────────────────────────────────────────
.PHONY: all install install-go install-node setup \
        up down build logs ps \
        backend-run backend-build backend-test backend-tidy \
        db-reset db-shell \
        help

# ── Default ─────────────────────────────────────────────────────────────────
all: help

# ── Dependency Installation ─────────────────────────────────────────────────

## install: Install ALL dependencies (Go modules + Node packages)
install: install-go install-node
	@echo ""
	@echo "All dependencies installed."
	@echo "Next: run 'make setup' to create your .env file, then 'make up'."

## install-go: Download and verify Go module dependencies
install-go:
	@echo "[Go] Downloading modules..."
	cd backend && go mod download
	@echo "[Go] Running go mod tidy..."
	cd backend && go mod tidy
	@echo "[Go] Done."

## install-node: Install Node.js packages for the React frontend
install-node:
	@echo "[Node] Installing frontend packages..."
	cd frontend && npm install
	@echo "[Node] Done."

# ── Project Setup ────────────────────────────────────────────────────────────

## setup: Install deps + create .env from .env.example (if not already present)
setup: install
	@if [ ! -f .env ]; then \
	    $(CP) .env.example .env; \
	    echo ""; \
	    echo ".env created from .env.example."; \
	    echo "ACTION REQUIRED: open .env and set SESSION_SECRET to a random value."; \
	    echo "  Linux/Mac: openssl rand -hex 32"; \
	    echo "  Windows  : powershell -Command \"[System.Web.Security.Membership]::GeneratePassword(32,4)\""; \
	    echo "             or use any 64-char hex string."; \
	else \
	    echo ".env already exists — skipping copy."; \
	fi

# ── Docker Operations ────────────────────────────────────────────────────────

## up: Build images and start all containers (db + backend + frontend)
up:
	$(DOCKER_COMPOSE) up --build

## up-detach: Start all containers in the background
up-detach:
	$(DOCKER_COMPOSE) up --build -d

## down: Stop and remove containers (data volume is preserved)
down:
	$(DOCKER_COMPOSE) down

## logs: Tail logs from all running containers
logs:
	$(DOCKER_COMPOSE) logs -f

## ps: Show running container status
ps:
	$(DOCKER_COMPOSE) ps

## build: Build all Docker images without starting
build:
	$(DOCKER_COMPOSE) build

# ── Backend ──────────────────────────────────────────────────────────────────

## backend-run: Run the Go backend locally (requires local Go + running DB)
backend-run:
	cd backend && go run ./cmd/server

## backend-build: Compile the Go backend binary to backend/bin/server
backend-build:
	cd backend && go build -o bin/server ./cmd/server

## backend-test: Run Go tests with race detector
backend-test:
	cd backend && go test ./... -v -race

## backend-tidy: Tidy Go modules (update go.sum)
backend-tidy:
	cd backend && go mod tidy

# ── Database ─────────────────────────────────────────────────────────────────

## db-reset: ⚠ Destroy database volume and restart fresh (all data lost)
db-reset:
	@echo "WARNING: This will delete all data in the database."
	@echo "Press Ctrl+C within 5 seconds to cancel..."
	@sleep 5
	$(DOCKER_COMPOSE) down -v
	$(DOCKER_COMPOSE) up --build -d db
	@echo "Database reset complete. Run 'make up' to start all services."

## db-shell: Open a psql shell inside the running db container
db-shell:
	$(DOCKER_COMPOSE) exec db psql -U bankflow -d bankflow

# ── Help ─────────────────────────────────────────────────────────────────────

## help: Show this help message
help:
	@echo ""
	@echo "BankFlow — Available Make Targets"
	@echo "Detected OS: $(DETECTED_OS)"
	@echo "Docker Compose: $(DOCKER_COMPOSE)"
	@echo ""
	@echo "  SETUP"
	@echo "    make install        Install Go modules + Node packages"
	@echo "    make install-go     Install Go modules only"
	@echo "    make install-node   Install Node packages only"
	@echo "    make setup          install + create .env from .env.example"
	@echo ""
	@echo "  DOCKER"
	@echo "    make up             Build images + start all services (foreground)"
	@echo "    make up-detach      Build images + start all services (background)"
	@echo "    make down           Stop containers (keeps data)"
	@echo "    make build          Build images only"
	@echo "    make logs           Tail container logs"
	@echo "    make ps             Show container status"
	@echo ""
	@echo "  BACKEND (local dev)"
	@echo "    make backend-run    Run Go server locally"
	@echo "    make backend-build  Compile binary to backend/bin/server"
	@echo "    make backend-test   Run tests with race detector"
	@echo "    make backend-tidy   Tidy go.mod / go.sum"
	@echo ""
	@echo "  DATABASE"
	@echo "    make db-reset       ⚠ Destroy DB volume and restart fresh"
	@echo "    make db-shell       Open psql shell in running DB container"
	@echo ""
	@echo "  TYPICAL WORKFLOW"
	@echo "    1. make setup       (first time only)"
	@echo "    2. Edit .env → set SESSION_SECRET"
	@echo "    3. make up"
	@echo "    4. Open http://localhost:3000"
	@echo ""
