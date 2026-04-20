# BankFlow Implementation Assumptions

Reproduces all 12 assumptions from HLD section 3 with implementation notes.

| # | Assumption | Impact if Wrong | Implementation Notes |
|---|-----------|-----------------|---------------------|
| A1 | IMPS transfers are internal-only; no external bank connectivity. | Requires NPCI/bank API integration and async settlement. | `TransactionService.Transfer` looks up recipient by account_number within the local `accounts` table only. |
| A2 | A single user maps to exactly one bank account. | Multi-account requires schema and authorization changes. | `AccountRepository.GetAccountByUserID` returns the single account row. All handlers derive account from userID. |
| A3 | PAN and Aadhaar accepted as provided; no format regex or external API validation in v1. | Requires external KYC API integration. | Fields stored as-provided. Basic non-empty check only. **TODO: ENCRYPT BEFORE PRODUCTION** (see A9). |
| A4 | No email verification step required after signup. | Adds email service dependency and confirmation flow. | Signup immediately creates an active account and session. |
| A5 | Scheduler runs in-process as a Go goroutine; no separate worker service. | Horizontal scaling requires externalizing scheduler to Redis/pg_advisory_lock. | `scheduler.Scheduler` uses robfig/cron v3 in the same process as the API. On multi-instance deployment, add a distributed lock before calling `ExecuteDueSchedules`. |
| A6 | Monetary amounts stored as NUMERIC(15,2); only INR supported. | Multi-currency requires currency column, exchange rate service. | `accounts.balance` and `transactions.amount` are NUMERIC(15,2). Go uses float64 internally (acceptable for simulation; use shopspring/decimal for production). |
| A7 | System runs over HTTP locally; HTTPS is a production deployment concern. | TLS termination must be added before production launch. | docker-compose.yml exposes plain HTTP. Add TLS at nginx Ingress in production. |
| A8 | No admin role exists in v1. | Admin features require RBAC layer. | No admin endpoints or roles implemented. |
| A9 | KYC fields (PAN, Aadhaar) stored as plain text in v1. | Production requires AES-256-GCM encryption at rest per Indian IT Act / DPDP Act. | **Blocking pre-production task.** Add encryption in `user_repository.go` CreateUser and GetUser methods using a KMS-managed key. |
| A10 | Docker and Docker Compose are installed on the developer machine. | Deployment docs must cover installation. | README.md lists Docker 24+ and Docker Compose v2+ as the only prerequisites. |
| A11 | IMPS_LIMIT_INR default ₹2,00,000, configurable via env. | Requires config change on regulatory update (no code deploy). | `IMPS_LIMIT_INR` is read once at startup in `main.go` and passed to `TransactionService`. Changing the env var and restarting the container applies the new limit with no code change. |
| A12 | Scheduled payment failures for recurring schedules retry automatically at next interval. | Alternative: dead-letter queue with manual retry. | In `SchedulerService.ExecuteDueSchedules`: on transfer failure for recurring type, status stays `active` and `next_run_at` is advanced to the next interval. The failure is recorded in `audit_log`. |
