# NexVault — Architecture & Design Document

## Table of Contents
1. [Overview](#overview)
2. [Assumptions](#assumptions)
3. [System Architecture](#system-architecture)
4. [Infrastructure & Docker](#infrastructure--docker)
5. [Database](#database)
6. [Backend](#backend)
7. [Frontend](#frontend)
8. [API Reference](#api-reference)
9. [Core Flows](#core-flows)
10. [Security Model](#security-model)
11. [Concurrency & Integrity Guarantees](#concurrency--integrity-guarantees)
12. [Scheduled Payments](#scheduled-payments)
13. [Test Seed Data](#test-seed-data)

---

## Overview

NexVault is an Indian banking simulation web application. It supports user registration, IMPS fund transfers, deposits, withdrawals, transaction history, transaction reversals, and automated scheduled payments — all with production-grade concurrency safety, audit logging, and session-based authentication.

**Tech stack:** Go (backend) · React/Vite (frontend) · PostgreSQL 15 (data) · Docker Compose (orchestration) · Nginx (static serving)

---

## Assumptions

### Business Rules
- Every user has exactly one bank account created at signup.
- Account numbers are 12-digit zero-padded random numbers (e.g. `000000000001`).
- The only supported inter-bank transfer method is **IMPS** (Immediate Payment Service).
- IMPS per-transaction cap: **₹2,00,000** (configurable via `IMPS_LIMIT_INR` env var).
- IMPS **daily limit** is tracked **per sender → recipient pair** (not per-sender globally). A user can transfer up to ₹2,00,000 to account A and another ₹2,00,000 to account B on the same day.
- Only **successful, non-reversed** IMPS transactions count toward the daily limit. A reversed transaction restores the sender's daily budget.
- Transfers to a dormant or suspended account are rejected.
- A user cannot transfer to themselves.
- Account balance can never drop below ₹0.
- Reversal is only available to the **original sender** of a successful IMPS transfer, and only once.

### Authentication & Sessions
- Authentication uses server-side sessions stored in PostgreSQL, not JWTs.
- Sessions expire after 24 hours (configurable via `SESSION_TTL_HOURS`).
- Session tokens are 128-character hex strings (64 random bytes) stored in an HTTP-only cookie named `nexvault_session`.
- Expired sessions are cleaned up hourly by a background goroutine.

### KYC / Identity
- PAN (Permanent Account Number) must be unique per user.
- Aadhaar number is collected but not validated against any external service.
- If a dormant account with the same PAN already exists in the system, new signup is blocked (`ACCOUNT_RESTRICTED` error) — this simulates a blacklisted PAN scenario.
- Signature is stored as the user's typed full name (no biometric).

### Scheduled Payments
- Two types: **one-time** (fires once at a set datetime) and **recurring** (daily / weekly / monthly).
- The scheduler polls every 1 minute for due payments.
- Scheduling to a dormant or inactive account is rejected at creation time.
- A scheduled payment can be cancelled any time while it is `active`.

---

## System Architecture

```
Browser (React SPA)
        │
        │  HTTP (port 3000 in dev, Nginx reverse-proxied)
        ▼
  [Nginx / Vite Dev]
        │
        │  HTTP API calls → /api/v1/*
        ▼
  [Go Backend :8080]
        │
        │  pgx connection pool (max 10 conns)
        ▼
  [PostgreSQL 15 :5432]
```

### Layered Backend Architecture

```
HTTP Request
     │
     ▼
[Chi Router + Middleware]
  - JSON content-type enforcement
  - Session authentication (injects account into context)
  - Request logging
     │
     ▼
[Handlers]  (thin layer — parse input, call service, write response)
     │
     ▼
[Services]  (all business logic — validation, transaction management, limits)
     │
     ▼
[Repositories]  (raw DB queries via pgx — no business logic)
     │
     ▼
[PostgreSQL]
```

---

## Infrastructure & Docker

### Services

| Service    | Image / Build       | Port  | Purpose                          |
|------------|---------------------|-------|----------------------------------|
| `db`       | postgres:15-alpine  | 5432  | Persistent PostgreSQL database   |
| `backend`  | ./backend (Go)      | 8080  | REST API server                  |
| `frontend` | ./frontend (Nginx)  | 3000  | React SPA served via Nginx       |

### Startup Order
1. `db` starts and passes health check (`pg_isready`)
2. `backend` starts, runs `Migrate()`, then starts HTTP server + background goroutines
3. `frontend` starts (depends on `backend` but no health check)

### Docker Compose key settings

```yaml
db:
  image: postgres:15-alpine
  volumes:
    - pgdata:/var/lib/postgresql/data          # persistent data
    - ./database:/docker-entrypoint-initdb.d   # schema.sql + seed.sql on first init

backend:
  env_file: .env
  environment:
    DATABASE_URL: postgres://bankflow:bankflow@db:5432/bankflow
  depends_on:
    db:
      condition: service_healthy
  restart: on-failure

frontend:
  build:
    args:
      VITE_API_BASE_URL: ${VITE_API_BASE_URL:-http://localhost:8080}
  ports:
    - "3000:3000"
```

### Environment Variables

| Variable              | Default                                        | Description                                 |
|-----------------------|------------------------------------------------|---------------------------------------------|
| `DATABASE_URL`        | `postgres://bankflow:bankflow@db:5432/bankflow`| PostgreSQL connection string                |
| `SESSION_SECRET`      | _(required)_                                   | Hex-encoded 32-byte random secret           |
| `IMPS_LIMIT_INR`      | `200000`                                       | Per-transaction and daily-pair IMPS cap (₹) |
| `PORT`                | `8080`                                         | Backend HTTP port                           |
| `SESSION_TTL_HOURS`   | `24`                                           | Session cookie and DB TTL in hours          |
| `SCHEDULER_INTERVAL`  | `1m`                                           | Documentation only; actual cron is `*/1 * * * *` |
| `VITE_API_BASE_URL`   | `http://localhost:8080`                        | Frontend → Backend base URL (build-time)    |

---

## Database

### Tables

#### `users`
| Column          | Type             | Constraints                  |
|-----------------|------------------|------------------------------|
| `id`            | UUID             | PK, default uuid_generate_v4 |
| `full_name`     | VARCHAR(255)     | NOT NULL                     |
| `email`         | VARCHAR(255)     | UNIQUE, NOT NULL             |
| `password_hash` | TEXT             | NOT NULL (bcrypt, cost=12)   |
| `pan`           | VARCHAR(20)      | UNIQUE, NOT NULL             |
| `aadhaar`       | VARCHAR(20)      | NOT NULL                     |
| `signature`     | TEXT             | NOT NULL (stored as full name)|
| `created_at`    | TIMESTAMPTZ      | default NOW()                |

#### `accounts`
| Column           | Type           | Constraints                                    |
|------------------|----------------|------------------------------------------------|
| `id`             | UUID           | PK                                             |
| `user_id`        | UUID           | FK → users.id ON DELETE CASCADE                |
| `account_number` | VARCHAR(20)    | UNIQUE, NOT NULL (12-digit zero-padded)        |
| `balance`        | NUMERIC(15,2)  | DEFAULT 0.00, CHECK >= 0                       |
| `status`         | VARCHAR(20)    | CHECK IN (active, dormant, suspended)          |
| `created_at`     | TIMESTAMPTZ    | default NOW()                                  |
| `updated_at`     | TIMESTAMPTZ    | default NOW()                                  |

#### `transactions`
| Column                 | Type           | Constraints                                        |
|------------------------|----------------|----------------------------------------------------|
| `id`                   | UUID           | PK                                                 |
| `type`                 | VARCHAR(30)    | CHECK IN (deposit, withdrawal, imps_transfer)      |
| `sender_account_id`    | UUID           | FK → accounts.id, nullable (null for deposits)     |
| `recipient_account_id` | UUID           | FK → accounts.id, nullable (null for withdrawals)  |
| `amount`               | NUMERIC(15,2)  | NOT NULL, CHECK > 0                                |
| `status`               | VARCHAR(20)    | CHECK IN (success, failed)                         |
| `failure_reason`       | TEXT           | nullable                                           |
| `reversal_of`          | UUID           | FK → transactions.id, nullable                     |
| `reversed`             | BOOLEAN        | DEFAULT false                                      |
| `created_at`           | TIMESTAMPTZ    | default NOW()                                      |

**Important indexes:**
- `idx_transactions_reversal_of` — UNIQUE partial index `ON transactions(reversal_of) WHERE reversal_of IS NOT NULL`. This is the DB-level idempotency guard for reversals: no two reversal records can point to the same original transaction.

#### `scheduled_payments`
| Column                    | Type           | Constraints                                  |
|---------------------------|----------------|----------------------------------------------|
| `id`                      | UUID           | PK                                           |
| `user_id`                 | UUID           | FK → users.id                                |
| `sender_account_id`       | UUID           | FK → accounts.id                             |
| `recipient_account_number`| VARCHAR(20)    | NOT NULL                                     |
| `amount`                  | NUMERIC(15,2)  | NOT NULL, CHECK > 0                          |
| `type`                    | VARCHAR(20)    | CHECK IN (one_time, recurring)               |
| `frequency`               | VARCHAR(20)    | CHECK IN (daily, weekly, monthly), nullable  |
| `scheduled_at`            | TIMESTAMPTZ    | nullable (used for one_time)                 |
| `next_run_at`             | TIMESTAMPTZ    | NOT NULL                                     |
| `status`                  | VARCHAR(20)    | CHECK IN (active, completed, cancelled, failed)|
| `created_at`              | TIMESTAMPTZ    | default NOW()                                |

#### `audit_log`
| Column                | Type           | Description                                  |
|-----------------------|----------------|----------------------------------------------|
| `id`                  | UUID           | PK                                           |
| `operation_type`      | VARCHAR(50)    | deposit / withdrawal / imps_transfer / imps_reversal / scheduled_payment |
| `initiator_account_id`| UUID           | FK → accounts.id, nullable                   |
| `target_account_id`   | UUID           | FK → accounts.id, nullable                   |
| `amount`              | NUMERIC(15,2)  | nullable                                     |
| `outcome`             | VARCHAR(20)    | CHECK IN (success, failure)                  |
| `failure_reason`      | TEXT           | nullable                                     |
| `metadata`            | JSONB          | nullable — extra context                     |
| `created_at`          | TIMESTAMPTZ    | default NOW()                                |

#### `sessions`
| Column       | Type         | Description                              |
|--------------|--------------|------------------------------------------|
| `id`         | VARCHAR(128) | PK — 128-char hex token (64 random bytes)|
| `user_id`    | UUID         | FK → users.id ON DELETE CASCADE          |
| `expires_at` | TIMESTAMPTZ  | Session expiry                           |
| `created_at` | TIMESTAMPTZ  | default NOW()                            |

### Startup Migrations (`Migrate()`)

Called on every backend startup (idempotent — safe to re-run):

```sql
-- 1. Add reversal columns if not present
ALTER TABLE IF EXISTS transactions ADD COLUMN IF NOT EXISTS reversal_of UUID REFERENCES transactions(id);
ALTER TABLE IF EXISTS transactions ADD COLUMN IF NOT EXISTS reversed BOOLEAN NOT NULL DEFAULT false;

-- 2. Add unique index for reversal idempotency
CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_reversal_of
  ON transactions(reversal_of) WHERE reversal_of IS NOT NULL;

-- 3. Remove legacy duplicate IMPS records (old code wrote 2 rows per transfer)
--    Keeps the row with the smaller UUID; skips rows referenced by a reversal.
DELETE FROM transactions a
USING transactions b
WHERE a.type = 'imps_transfer' AND b.type = 'imps_transfer'
  AND a.sender_account_id = b.sender_account_id
  AND a.recipient_account_id = b.recipient_account_id
  AND a.amount = b.amount AND a.status = b.status
  AND a.created_at = b.created_at
  AND a.reversal_of IS NULL AND b.reversal_of IS NULL
  AND a.id > b.id
  AND NOT EXISTS (SELECT 1 FROM transactions c WHERE c.reversal_of = a.id);
```

---

## Backend

### Package Structure

```
backend/
├── cmd/server/main.go              # Entrypoint: wires all dependencies, starts server
├── internal/
│   ├── handlers/
│   │   ├── router.go               # Chi router, middleware registration, route grouping
│   │   ├── auth_handler.go         # /auth/signup, /auth/login, /auth/logout
│   │   ├── account_handler.go      # /accounts/me
│   │   ├── transaction_handler.go  # /transactions (CRUD + reverse)
│   │   └── schedule_handler.go     # /schedules (CRUD + cancel)
│   ├── middleware/
│   │   ├── auth.go                 # Session validation, injects account into context
│   │   ├── json.go                 # Enforces Content-Type: application/json
│   │   └── logging.go              # Structured request logging
│   ├── models/
│   │   ├── user.go                 # User, SignupRequest, LoginRequest
│   │   ├── account.go              # Account, AccountMeResponse
│   │   ├── transaction.go          # Transaction, TransactionResponse, request types
│   │   ├── schedule.go             # ScheduledPayment, CreateScheduleRequest
│   │   ├── session.go              # Session, SessionContextKey
│   │   ├── audit.go                # AuditLog, AuditEntry
│   │   └── errors.go               # 16 typed AppError constants
│   ├── repository/
│   │   ├── db.go                   # pgxpool setup, Migrate(), WithTimeout()
│   │   ├── user_repository.go
│   │   ├── account_repository.go
│   │   ├── transaction_repository.go
│   │   ├── schedule_repository.go
│   │   ├── session_repository.go
│   │   └── audit_repository.go
│   ├── services/
│   │   ├── auth_service.go         # Login, Logout, session token creation
│   │   ├── user_service.go         # Signup: validation, PAN check, account creation
│   │   ├── account_service.go      # GetAccountDetails, transaction history
│   │   ├── transaction_service.go  # Deposit, Withdraw, Transfer, ReverseTransfer
│   │   ├── schedule_service.go     # CreateSchedule, ListSchedules, CancelSchedule
│   │   └── scheduler_service.go    # ExecuteDueSchedules (called by cron)
│   └── scheduler/
│       └── scheduler.go            # Cron job: runs ExecuteDueSchedules every 1 minute
```

### Error Codes

All application errors are returned as JSON `{ "code": "...", "message": "..." }` with appropriate HTTP status codes.

| Code                    | HTTP  | Meaning                                         |
|-------------------------|-------|-------------------------------------------------|
| `UNAUTHORIZED`          | 401   | No valid session                                |
| `FORBIDDEN`             | 403   | Authenticated but not permitted                 |
| `NOT_FOUND`             | 404   | Resource not found                              |
| `INVALID_AMOUNT`        | 422   | Amount ≤ 0 or more than 2 decimal places        |
| `INSUFFICIENT_FUNDS`    | 422   | Balance would drop below ₹0                    |
| `LIMIT_EXCEEDED`        | 422   | Single transfer > ₹2,00,000                     |
| `DAILY_LIMIT_EXCEEDED`  | 422   | Sender→Recipient total today would exceed ₹2L  |
| `ACCOUNT_NOT_FOUND`     | 404   | Recipient account number not found              |
| `ACCOUNT_INACTIVE`      | 422   | Sender or recipient is dormant/suspended        |
| `SELF_TRANSFER`         | 422   | Sender and recipient are the same account       |
| `ALREADY_REVERSED`      | 409   | Transaction was already reversed                |
| `NOT_REVERSIBLE`        | 422   | Transaction type/status does not allow reversal |
| `EMAIL_TAKEN`           | 409   | Email already registered                        |
| `PAN_TAKEN`             | 409   | PAN already registered                          |
| `ACCOUNT_RESTRICTED`    | 403   | PAN belongs to a dormant account (blacklisted)  |
| `SERIALIZATION_FAILURE` | 503   | Concurrency conflict after max retries          |
| `SERVICE_UNAVAILABLE`   | 503   | Unexpected DB / internal error                  |

---

## Frontend

### Page Routes

| Path          | Component        | Auth Required | Purpose                              |
|---------------|------------------|---------------|--------------------------------------|
| `/`           | Redirect         | No            | Redirects to `/dashboard`            |
| `/signup`     | SignupPage        | No            | User registration                    |
| `/login`      | LoginPage        | No            | Email/password login                 |
| `/dashboard`  | DashboardPage    | Yes           | Balance, actions, history, schedules |
| `/deposit`    | DepositPage      | Yes           | Deposit funds                        |
| `/withdraw`   | WithdrawPage     | Yes           | Withdraw funds                       |
| `/transfer`   | TransferPage     | Yes           | Batch IMPS transfers                 |
| `/schedule`   | SchedulePage     | Yes           | Create scheduled payment             |
| `*`           | NotFoundPage     | No            | 404 fallback                         |

### Component Tree

```
App
├── AuthContext (global auth state)
├── PublicRoutes
│   ├── LoginPage
│   └── SignupPage
└── ProtectedRoute (redirects to /login if no session)
    ├── DashboardPage
    │   ├── Navbar
    │   ├── TransactionTable
    │   │   └── (Reverse button per eligible row)
    │   └── ScheduleTable
    │       └── (Cancel button per active row)
    ├── DepositPage / WithdrawPage
    │   ├── Navbar
    │   └── FormField
    ├── TransferPage
    │   ├── Navbar
    │   └── (dynamic rows with per-row status)
    └── SchedulePage
        ├── Navbar
        └── FormField
```

### AuthContext

Provides to all components:

| Value             | Type      | Description                                                 |
|-------------------|-----------|-------------------------------------------------------------|
| `account`         | object    | `{ account_id, account_number, balance, status, full_name }`|
| `isAuthenticated` | boolean   | true when a valid session exists                            |
| `loading`         | boolean   | true during initial session hydration                       |
| `login()`         | function  | POST /auth/login, stores session cookie, refreshes account  |
| `logout()`        | function  | POST /auth/logout, clears context                           |
| `refreshAccount()`| function  | Re-fetches /accounts/me (called after transfers)            |

On mount: calls `GET /api/v1/accounts/me`. If 401 → `isAuthenticated = false`. Listens globally for `AUTH_EXPIRED_EVENT` (fired by `client.js` on any 401) to redirect to `/login`.

### API Client (`client.js`)

All API calls go through `apiFetch()` which:
- Prepends `/api/v1` to the path
- Sets `credentials: 'include'` (sends session cookie automatically)
- On 401 response: dispatches `AUTH_EXPIRED_EVENT` on `window`
- On non-OK response: parses JSON body and throws `{ code, message }`

---

## API Reference

### Auth

```
POST /api/v1/auth/signup
Body: { full_name, email, password, pan, aadhaar, signature }
Response 201: { account_number }
Errors: EMAIL_TAKEN, PAN_TAKEN, ACCOUNT_RESTRICTED

POST /api/v1/auth/login
Body: { email, password }
Response 200: { account_number }
Sets cookie: nexvault_session (HTTP-only, SameSite=Strict)
Errors: UNAUTHORIZED

POST /api/v1/auth/logout
Response 200: {}
Clears session cookie
```

### Account

```
GET /api/v1/accounts/me
Response 200: { account_id, account_number, balance, status, full_name, email, created_at }
Errors: UNAUTHORIZED
```

### Transactions

```
GET /api/v1/transactions?page=1&limit=20
Response 200: { transactions: [...], total, page, limit }
Transaction object: { id, type, sender_account_id, recipient_account_id, amount, status,
                      failure_reason, reversal_of, reversed, created_at,
                      sender_account_number, recipient_account_number }

POST /api/v1/transactions/deposit
Body: { amount }
Response 201: { transaction_id }
Errors: INVALID_AMOUNT, ACCOUNT_INACTIVE

POST /api/v1/transactions/withdraw
Body: { amount }
Response 201: { transaction_id }
Errors: INVALID_AMOUNT, INSUFFICIENT_FUNDS, ACCOUNT_INACTIVE

POST /api/v1/transactions/transfer
Body: { recipient_account_number, amount }
Response 201: { transaction_id }
Errors: INVALID_AMOUNT, LIMIT_EXCEEDED, DAILY_LIMIT_EXCEEDED,
        ACCOUNT_NOT_FOUND, ACCOUNT_INACTIVE, SELF_TRANSFER, INSUFFICIENT_FUNDS

POST /api/v1/transactions/{id}/reverse
Response 201: { transaction_id }   (ID of the new reversal transaction)
Errors: NOT_FOUND, NOT_REVERSIBLE, ALREADY_REVERSED, INSUFFICIENT_FUNDS
```

### Schedules

```
GET /api/v1/schedules
Response 200: { schedules: [...] }

POST /api/v1/schedules
Body: { recipient_account_number, amount, type, frequency?, scheduled_at? }
Response 201: { schedule_id }
Errors: INVALID_AMOUNT, ACCOUNT_NOT_FOUND, ACCOUNT_INACTIVE

DELETE /api/v1/schedules/{id}
Response 200: {}
Errors: NOT_FOUND, FORBIDDEN
```

---

## Core Flows

### 1. Signup Flow

```
Frontend          Backend               DB
   │                  │                   │
   │── POST /signup ──▶                   │
   │                  │── Check PAN in dormant accounts ──▶
   │                  │◀── exists? → ACCOUNT_RESTRICTED ──│
   │                  │── Check email unique ─────────────▶
   │                  │── Check PAN unique ────────────────▶
   │                  │── Hash password (bcrypt cost=12) ──│
   │                  │── BEGIN TRANSACTION ───────────────▶
   │                  │── INSERT users ────────────────────▶
   │                  │── INSERT accounts (12-digit num) ──▶
   │                  │── COMMIT ──────────────────────────▶
   │◀── 201 { account_number } ──────────│
```

### 2. Login Flow

```
Frontend          Backend               DB
   │                  │                   │
   │── POST /login ───▶                   │
   │                  │── Lookup user by email ──────────▶
   │                  │── bcrypt.Compare(hash, password) ─│
   │                  │── Generate 64-byte random token ──│
   │                  │── INSERT sessions (TTL=24h) ──────▶
   │◀── 200 + Set-Cookie: nexvault_session ─────────────│
```

### 3. IMPS Transfer Flow

```
Frontend                  Backend (Transfer service)           DB
   │                            │                               │
   │── POST /transfer ──────────▶                               │
   │                            │ 1. Validate amount + limit    │
   │                            │ 2. Resolve recipient by acc#  │
   │                            │ 3. BEGIN READ COMMITTED TX    │
   │                            │ 4. Lock accounts in UUID order│
   │                            │    (prevents A→B/B→A deadlock)│
   │                            │ 5. Check sender status/balance│
   │                            │ 6. Check recipient status     │
   │                            │ 7. GetDailyTransferredToPair  │
   │                            │    (success + non-reversed    │
   │                            │     today, sender→recipient)  │
   │                            │ 8. UPDATE sender balance -amt │
   │                            │ 9. UPDATE recipient balance   │
   │                            │ 10. INSERT transactions (1 row│
   │                            │     both parties see it via OR│
   │                            │     query on list endpoint)   │
   │                            │ 11. INSERT audit_log          │
   │                            │ 12. COMMIT                    │
   │◀── 201 { transaction_id } ─│                               │
   │                            │                               │
   │ (on any failure)           │ 13. ROLLBACK                  │
   │                            │ 14. RecordFailedTransaction   │
   │                            │     (separate pool conn,      │
   │                            │      persists outside rolled  │
   │                            │      back tx)                 │
   │◀── 4xx { code, message } ──│                               │
```

### 4. Transaction Reversal Flow

```
Frontend              Backend (ReverseTransfer)           DB
   │                       │                               │
   │── POST /{id}/reverse ─▶                               │
   │                       │ 1. GetTransactionByID (no lock)│
   │                       │ 2. Validate: type=IMPS,        │
   │                       │    status=success,             │
   │                       │    caller=original sender,     │
   │                       │    reversal_of=NULL,           │
   │                       │    reversed=false              │
   │                       │ 3. BEGIN SERIALIZABLE TX       │
   │                       │ 4. GetTransactionByIDForUpdate │
   │                       │    (re-check reversed under    │
   │                       │     row lock — TOCTOU guard)   │
   │                       │ 5. Lock both accounts          │
   │                       │ 6. Check recipient balance ≥ amt│
   │                       │ 7. UPDATE recipient balance -amt│
   │                       │ 8. UPDATE sender balance +amt  │
   │                       │ 9. SET reversed=true on orig   │
   │                       │ 10. INSERT reversal tx record  │
   │                       │     (UNIQUE INDEX on reversal_of│
   │                       │      catches any DB-level race) │
   │                       │ 11. COMMIT                     │
   │◀── 201 { transaction_id }─│                            │
```

### 5. Scheduled Payment Execution

```
Scheduler (every 1 min)       SchedulerService              DB
        │                           │                         │
        │── ExecuteDueSchedules ────▶                         │
        │                           │── Fetch active schedules│
        │                           │   WHERE next_run_at <=  │
        │                           │   NOW()                 │
        │                           │                         │
        │                    For each due schedule:           │
        │                           │── Call Transfer()       │
        │                           │   (full IMPS flow)      │
        │                           │                         │
        │                    On success:                      │
        │                           │── one_time → status=completed
        │                           │── recurring → next_run_at += frequency
        │                           │                         │
        │                    On failure:                      │
        │                           │── status=failed         │
```

---

## Security Model

### Session Cookie
- Name: `nexvault_session`
- Flags: `HttpOnly`, `SameSite=Strict`, `Path=/`
- Storage: PostgreSQL `sessions` table (not in-memory)
- Expiry: 24 hours from login (configurable)
- Cleanup: background goroutine runs every hour, deletes expired rows

### Password Storage
- Bcrypt, cost factor = 12
- Login error message is generic ("invalid credentials") — no enumeration possible

### KYC Gating
- Dormant-PAN check at signup: if a dormant account already exists with the same PAN, signup is rejected with `ACCOUNT_RESTRICTED`. This prevents re-registration by blacklisted users.

### Audit Trail
- Every deposit, withdrawal, transfer, reversal, and scheduled payment execution writes a row to `audit_log` (success and failure both logged).
- Audit writes inside the transaction (success case) and outside the transaction (failure case, so the record persists after rollback).

---

## Concurrency & Integrity Guarantees

### Transfer: READ COMMITTED + SELECT FOR UPDATE
- Two concurrent transfers involving the same account queue at the row lock rather than aborting each other (unlike SERIALIZABLE which would cause false aborts).
- Both account rows are locked in **ascending UUID order** before any read. This eliminates deadlocks from A→B / B→A transfers arriving concurrently.
- The daily limit query runs inside the locked transaction, so concurrent transfers to the same recipient also serialize correctly.

### Reversal: SERIALIZABLE + Two-Layer Idempotency
- Layer 1 (Application): `reversed` flag is re-read under `SELECT FOR UPDATE` inside the transaction. The second concurrent reversal attempt sees `reversed=true` and returns `ALREADY_REVERSED`.
- Layer 2 (Database): `UNIQUE INDEX ON transactions(reversal_of) WHERE reversal_of IS NOT NULL`. Even if the application check is bypassed, the DB will reject a second reversal INSERT with a constraint violation.

### Balance Non-Negative
- `accounts.balance` has a `CHECK (balance >= 0)` constraint as a last-resort DB guard.
- Application-level check (`sender.Balance - amount < transferFloor`) runs before the UPDATE.

### Failed Transaction Logging
- Failed transfer attempts are recorded in `transactions` with `status='failed'` using a separate pool connection (outside the rolled-back transaction). This ensures the failure is persisted even though the money-movement transaction was rolled back.

---

## Scheduled Payments

### One-Time Payment
- `scheduled_at` stores the target datetime.
- `next_run_at` is set to `scheduled_at` at creation.
- On execution: `status` → `completed`.

### Recurring Payment
- `frequency`: `daily` | `weekly` | `monthly`
- `next_run_at` advances by the frequency interval after each successful execution.
- Stays `active` until cancelled.

### Failure Handling
- If execution fails (e.g. insufficient funds, inactive recipient), `status` → `failed`.
- Recurring payments stop on first failure — they do not auto-retry.

### Cancellation
- Any `active` schedule can be cancelled via `DELETE /api/v1/schedules/{id}`.
- Only the owning user can cancel their own schedules (FORBIDDEN otherwise).
- Dormant recipient is checked at **creation time** — scheduling to an inactive account is rejected immediately rather than failing silently at execution time.

---

## Test Seed Data

| Field          | Alice (active)                       | Bob (dormant)                        |
|----------------|--------------------------------------|--------------------------------------|
| Email          | alice@bankflow.com                   | bob@bankflow.com                     |
| Password       | `password123`                        | `password123`                        |
| PAN            | ABCDE1234F                           | XYZAB5678G                           |
| Account No.    | `000000000001`                       | `000000000002`                       |
| Balance        | ₹1,00,000.00                         | ₹0.00                                |
| Status         | active                               | **dormant**                          |

Bob's account is dormant intentionally:
- Transfers to `000000000002` are rejected (`ACCOUNT_INACTIVE`).
- Attempting to sign up with PAN `XYZAB5678G` is rejected (`ACCOUNT_RESTRICTED`).
- Scheduling a payment to `000000000002` is rejected at creation.

---

_Last updated: 2026-04-19_
