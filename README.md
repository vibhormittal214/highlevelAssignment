# BankFlow — Indian Banking Simulation Platform

A production-quality Indian retail banking simulation implementing core banking workflows: KYC onboarding, IMPS transfers, scheduled payments, and immutable audit logging — built with Go, React, and PostgreSQL.

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/) 24+
- [Docker Compose](https://docs.docker.com/compose/install/) v2+

That is all. No Go or Node installation required for running via Docker.

## Quick Start

```bash
# 1. Clone / navigate to the project root
cd highlevelAssign

# 2. Create your environment file
cp .env.example .env

# 3. Set SESSION_SECRET (required — no default)
#    On Linux/macOS:
openssl rand -hex 32
#    Paste the output as SESSION_SECRET in .env

# 4. Boot the entire stack
docker-compose up --build

# Services:
#   Frontend  → http://localhost:3000
#   Backend   → http://localhost:8080
#   Database  → localhost:5432 (bankflow / bankflow)
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_URL` | postgres://bankflow:bankflow@db:5432/bankflow | PostgreSQL connection string |
| `SESSION_SECRET` | **required** | Entropy source for session tokens; generate with `openssl rand -hex 32` |
| `IMPS_LIMIT_INR` | `200000` | Per-transaction IMPS cap (₹2,00,000 per NPCI guidelines) |
| `PORT` | `8080` | Backend HTTP server port |
| `SESSION_TTL_HOURS` | `24` | Session expiry in hours |
| `SCHEDULER_INTERVAL` | `1m` | Scheduled payment polling interval |
| `VITE_API_BASE_URL` | `http://localhost:8080` | API base URL baked into frontend build |

## Service Ports

| Service | Port |
|---------|------|
| Frontend (React SPA) | 3000 |
| Backend (Go REST API) | 8080 |
| Database (PostgreSQL) | 5432 |

## How Concurrency is Handled

All balance-modifying operations (deposit, withdrawal, IMPS transfer) run inside **PostgreSQL SERIALIZABLE transactions**. This prevents:
- Dirty reads
- Non-repeatable reads
- Phantom reads
- Write skew / lost updates

When PostgreSQL detects a serialization conflict (error code `40001`), the Go backend automatically retries up to **3 times** with exponential backoff (50ms → 150ms → 450ms). If all retries fail, the client receives `409 SERIALIZATION_FAILURE`.

The in-process scheduler uses `SELECT FOR UPDATE SKIP LOCKED` to prevent two concurrent scheduler ticks from processing the same scheduled payment.

See [docs/concurrency-strategy.md](docs/concurrency-strategy.md) for full details.

## Example API Calls

```bash
# Signup
curl -c cookies.txt -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Priya Sharma","email":"priya@example.com","password":"password123","pan":"ABCPS1234A","aadhaar":"123456789012","signature":"Priya Sharma"}'

# Login
curl -c cookies.txt -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"priya@example.com","password":"password123"}'

# Get account details
curl -b cookies.txt http://localhost:8080/api/v1/accounts/me

# Deposit ₹50,000
curl -b cookies.txt -X POST http://localhost:8080/api/v1/transactions/deposit \
  -H "Content-Type: application/json" \
  -d '{"amount":50000}'

# Transfer ₹10,000 to another account
curl -b cookies.txt -X POST http://localhost:8080/api/v1/transactions/transfer \
  -H "Content-Type: application/json" \
  -d '{"recipient_account_number":"000000000002","amount":10000}'

# List transactions (paginated)
curl -b cookies.txt "http://localhost:8080/api/v1/transactions?page=1&limit=20"

# Create a scheduled recurring payment
curl -b cookies.txt -X POST http://localhost:8080/api/v1/schedules \
  -H "Content-Type: application/json" \
  -d '{"recipient_account_number":"000000000002","amount":5000,"type":"recurring","frequency":"monthly"}'

# Logout
curl -b cookies.txt -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Content-Type: application/json"
```

## Project Structure

```
highlevelAssign/
├── docker-compose.yml
├── .env.example
├── database/
│   ├── schema.sql          ← DDL: all 6 tables, indexes, constraints
│   └── seed.sql            ← Test data (2 users, 1 active + 1 dormant account)
├── backend/
│   ├── cmd/server/main.go  ← Entry point
│   └── internal/
│       ├── models/         ← Domain structs
│       ├── repository/     ← SQL queries
│       ├── services/       ← Business logic
│       ├── handlers/       ← HTTP request/response
│       ├── middleware/      ← Session auth, logging, JSON enforcement
│       └── scheduler/      ← Cron goroutine
└── frontend/
    └── src/
        ├── api/            ← API client functions
        ├── context/        ← AuthContext
        ├── components/     ← Reusable UI components
        ├── pages/          ← Route-level page components
        └── utils/          ← INR/IST formatters, validators
```

## Running Tests

```bash
cd backend
go test ./... -v -race
```

## Resetting the Database

```bash
docker-compose down -v   # removes pgdata volume
docker-compose up --build
```
