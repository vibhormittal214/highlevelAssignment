# BankFlow API Specification

Base URL: `http://localhost:8080/api/v1`  
Auth: `bankflow_session` HttpOnly cookie (set by login/signup, sent automatically by browser)  
Format: `application/json` (required on all mutating requests)

## Error Envelope

All errors return:
```json
{ "error": "ERROR_CODE", "message": "Human-readable description." }
```

## Health Check

### GET /health
No auth required.
```json
{ "status": "ok" }
```

---

## Authentication

### POST /auth/signup
Register a new user and open a bank account.

**Request:**
```json
{
  "full_name": "Priya Sharma",
  "email": "priya@example.com",
  "password": "password123",
  "pan": "ABCPS1234A",
  "aadhaar": "123456789012",
  "signature": "Priya Sharma"
}
```

**Success 201:**
```json
{ "account_number": "048291038472", "message": "Account created successfully." }
```
Also sets `Set-Cookie: bankflow_session=<token>; HttpOnly; SameSite=Strict`.

**Errors:**
| Code | HTTP | Condition |
|------|------|-----------|
| INVALID_INPUT | 422 | Missing/invalid fields |
| EMAIL_TAKEN | 409 | Email already registered |
| PAN_TAKEN | 409 | PAN already registered |
| ACCOUNT_RESTRICTED | 409 | Existing dormant/suspended account for this PAN |

---

### POST /auth/login

**Request:**
```json
{ "email": "priya@example.com", "password": "password123" }
```

**Success 200:**
```json
{ "message": "Logged in successfully." }
```
Sets session cookie.

**Errors:**
| Code | HTTP | Condition |
|------|------|-----------|
| INVALID_CREDENTIALS | 401 | Wrong email or password (generic — no enumeration) |

---

### POST /auth/logout
Requires auth.

**Success 200:**
```json
{ "message": "Logged out successfully." }
```
Clears session cookie.

---

## Account

### GET /accounts/me
Requires auth.

**Success 200:**
```json
{
  "account_id": "aaaaaaaa-...",
  "account_number": "048291038472",
  "balance": "95000.00",
  "full_name": "Priya Sharma",
  "status": "active"
}
```
Note: `balance` is returned as a string to avoid floating-point precision issues.

---

## Transactions

### GET /transactions
Requires auth. Query params: `page` (default 1), `limit` (default 20, max 100).

```
GET /transactions?page=1&limit=20
```

**Success 200:**
```json
{
  "transactions": [
    {
      "id": "uuid",
      "type": "imps_transfer",
      "sender_account_id": "uuid",
      "recipient_account_id": "uuid",
      "amount": 10000.00,
      "status": "success",
      "failure_reason": null,
      "created_at": "2026-04-19T08:30:00Z"
    }
  ],
  "total": 47,
  "page": 1,
  "limit": 20
}
```

---

### POST /transactions/deposit
Requires auth.

**Request:**
```json
{ "amount": 50000 }
```

**Success 200:**
```json
{ "transaction_id": "uuid" }
```

**Errors:** `INVALID_AMOUNT`, `ACCOUNT_INACTIVE`

---

### POST /transactions/withdraw
Requires auth.

**Request:**
```json
{ "amount": 10000 }
```

**Success 200:**
```json
{ "transaction_id": "uuid" }
```

**Errors:** `INVALID_AMOUNT`, `INSUFFICIENT_FUNDS`, `ACCOUNT_INACTIVE`

---

### POST /transactions/transfer
Requires auth.

**Request:**
```json
{ "recipient_account_number": "000000000001", "amount": 25000 }
```

**Success 200:**
```json
{ "transaction_id": "uuid" }
```

**Errors:**
| Code | HTTP | Condition |
|------|------|-----------|
| INVALID_AMOUNT | 422 | Amount ≤ 0 or >2 decimals |
| LIMIT_EXCEEDED | 422 | Amount > IMPS_LIMIT_INR |
| INSUFFICIENT_FUNDS | 422 | Sender balance < amount |
| ACCOUNT_NOT_FOUND | 422 | Recipient does not exist |
| ACCOUNT_INACTIVE | 422 | Sender or recipient not active |
| SELF_TRANSFER | 422 | Sender = recipient |
| SERIALIZATION_FAILURE | 409 | All retries exhausted |

---

## Schedules

### GET /schedules
Requires auth.

**Success 200:**
```json
[
  {
    "id": "uuid",
    "user_id": "uuid",
    "sender_account_id": "uuid",
    "recipient_account_number": "000000000002",
    "amount": 5000.00,
    "type": "recurring",
    "frequency": "monthly",
    "scheduled_at": null,
    "next_run_at": "2026-05-19T00:00:00Z",
    "status": "active",
    "created_at": "2026-04-19T10:00:00Z"
  }
]
```

---

### POST /schedules
Requires auth.

**One-time request:**
```json
{
  "recipient_account_number": "000000000002",
  "amount": 10000,
  "type": "one_time",
  "scheduled_at": "2026-04-30T10:00:00Z"
}
```

**Recurring request:**
```json
{
  "recipient_account_number": "000000000002",
  "amount": 5000,
  "type": "recurring",
  "frequency": "monthly"
}
```

**Success 201:**
```json
{ "schedule_id": "uuid" }
```

**Errors:** `INVALID_AMOUNT`, `INVALID_INPUT` (missing fields), `ACCOUNT_NOT_FOUND`, `ACCOUNT_INACTIVE`

---

### DELETE /schedules/:id
Requires auth. Content-Type: application/json required.

**Success 200:**
```json
{ "message": "Schedule cancelled successfully." }
```

**Errors:**
| Code | HTTP | Condition |
|------|------|-----------|
| NOT_FOUND | 404 | Schedule ID not found |
| FORBIDDEN | 403 | Schedule belongs to another user |
| SCHEDULE_NOT_ACTIVE | 422 | Schedule is not in active status |

---

## Example curl Workflow

```bash
# 1. Signup
curl -c cookies.txt -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Alice","email":"alice@test.com","password":"password123","pan":"ABCDE1234F","aadhaar":"123456789012","signature":"Alice"}'

# 2. Get account
curl -b cookies.txt http://localhost:8080/api/v1/accounts/me

# 3. Deposit
curl -b cookies.txt -X POST http://localhost:8080/api/v1/transactions/deposit \
  -H "Content-Type: application/json" -d '{"amount":100000}'

# 4. Create second user (in another terminal with cookies2.txt)
curl -c cookies2.txt -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{"full_name":"Bob","email":"bob2@test.com","password":"password123","pan":"XYZDE5678G","aadhaar":"987654321098","signature":"Bob"}'

# 5. Transfer from Alice to Bob
curl -b cookies.txt -X POST http://localhost:8080/api/v1/transactions/transfer \
  -H "Content-Type: application/json" \
  -d '{"recipient_account_number":"<bobs_account_number>","amount":25000}'

# 6. Schedule monthly payment
curl -b cookies.txt -X POST http://localhost:8080/api/v1/schedules \
  -H "Content-Type: application/json" \
  -d '{"recipient_account_number":"<bobs_account_number>","amount":5000,"type":"recurring","frequency":"monthly"}'

# 7. List transactions
curl -b cookies.txt "http://localhost:8080/api/v1/transactions?page=1&limit=10"

# 8. Logout
curl -b cookies.txt -X POST http://localhost:8080/api/v1/auth/logout \
  -H "Content-Type: application/json"
```
