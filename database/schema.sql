-- BankFlow Database Schema
-- Executed automatically by PostgreSQL docker-entrypoint-initdb.d on first container boot.
-- Order matters: tables are created in FK dependency order.

CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- ============================================================
-- 1. USERS
-- ============================================================
CREATE TABLE IF NOT EXISTS users (
    id            UUID        DEFAULT uuid_generate_v4() PRIMARY KEY,
    full_name     VARCHAR(255) NOT NULL,
    email         VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT        NOT NULL,
    pan           VARCHAR(20) UNIQUE NOT NULL,
    aadhaar       VARCHAR(20) NOT NULL,
    signature     TEXT        NOT NULL,
    created_at    TIMESTAMPTZ DEFAULT NOW()
);

-- ============================================================
-- 2. ACCOUNTS
-- ============================================================
CREATE TABLE IF NOT EXISTS accounts (
    id             UUID          DEFAULT uuid_generate_v4() PRIMARY KEY,
    user_id        UUID          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_number VARCHAR(20)   UNIQUE NOT NULL,
    balance        NUMERIC(15,2) NOT NULL DEFAULT 0.00 CHECK (balance >= 0),
    status         VARCHAR(20)   NOT NULL DEFAULT 'active'
                                 CHECK (status IN ('active', 'dormant', 'suspended')),
    created_at     TIMESTAMPTZ   DEFAULT NOW(),
    updated_at     TIMESTAMPTZ   DEFAULT NOW()
);

-- ============================================================
-- 3. TRANSACTIONS
-- ============================================================
CREATE TABLE IF NOT EXISTS transactions (
    id                   UUID          DEFAULT uuid_generate_v4() PRIMARY KEY,
    type                 VARCHAR(30)   NOT NULL
                                       CHECK (type IN ('deposit', 'withdrawal', 'imps_transfer')),
    sender_account_id    UUID          REFERENCES accounts(id),
    recipient_account_id UUID          REFERENCES accounts(id),
    amount               NUMERIC(15,2) NOT NULL CHECK (amount > 0),
    status               VARCHAR(20)   NOT NULL CHECK (status IN ('success', 'failed')),
    failure_reason       TEXT,
    reversal_of          UUID          REFERENCES transactions(id),
    reversed             BOOLEAN       NOT NULL DEFAULT false,
    created_at           TIMESTAMPTZ   DEFAULT NOW()
);

-- ============================================================
-- 4. SCHEDULED_PAYMENTS
-- ============================================================
CREATE TABLE IF NOT EXISTS scheduled_payments (
    id                       UUID          DEFAULT uuid_generate_v4() PRIMARY KEY,
    user_id                  UUID          NOT NULL REFERENCES users(id),
    sender_account_id        UUID          NOT NULL REFERENCES accounts(id),
    recipient_account_number VARCHAR(20)   NOT NULL,
    amount                   NUMERIC(15,2) NOT NULL CHECK (amount > 0),
    type                     VARCHAR(20)   NOT NULL CHECK (type IN ('one_time', 'recurring')),
    frequency                VARCHAR(20)   CHECK (frequency IN ('daily', 'weekly', 'monthly')),
    scheduled_at             TIMESTAMPTZ,
    next_run_at              TIMESTAMPTZ   NOT NULL,
    status                   VARCHAR(20)   NOT NULL DEFAULT 'active'
                                           CHECK (status IN ('active', 'completed', 'cancelled', 'failed')),
    created_at               TIMESTAMPTZ   DEFAULT NOW()
);

-- ============================================================
-- 5. AUDIT_LOG
-- ============================================================
CREATE TABLE IF NOT EXISTS audit_log (
    id                   UUID          DEFAULT uuid_generate_v4() PRIMARY KEY,
    operation_type       VARCHAR(50)   NOT NULL,
    initiator_account_id UUID          REFERENCES accounts(id),
    target_account_id    UUID          REFERENCES accounts(id),
    amount               NUMERIC(15,2),
    outcome              VARCHAR(20)   NOT NULL CHECK (outcome IN ('success', 'failure')),
    failure_reason       TEXT,
    metadata             JSONB,
    created_at           TIMESTAMPTZ   DEFAULT NOW()
);

-- ============================================================
-- 6. SESSIONS
-- ============================================================
CREATE TABLE IF NOT EXISTS sessions (
    id         VARCHAR(128) PRIMARY KEY,
    user_id    UUID         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ  NOT NULL,
    created_at TIMESTAMPTZ  DEFAULT NOW()
);

-- ============================================================
-- INDEXES (from HLD section 12.2)
-- ============================================================
CREATE INDEX IF NOT EXISTS idx_accounts_user_id
    ON accounts(user_id);

CREATE INDEX IF NOT EXISTS idx_accounts_account_number
    ON accounts(account_number);

CREATE INDEX IF NOT EXISTS idx_users_pan
    ON users(pan);

CREATE INDEX IF NOT EXISTS idx_transactions_sender
    ON transactions(sender_account_id);

CREATE INDEX IF NOT EXISTS idx_transactions_recipient
    ON transactions(recipient_account_id);

CREATE INDEX IF NOT EXISTS idx_scheduled_payments_status_next_run
    ON scheduled_payments(status, next_run_at);

CREATE INDEX IF NOT EXISTS idx_audit_log_initiator
    ON audit_log(initiator_account_id);

CREATE INDEX IF NOT EXISTS idx_audit_log_created_at
    ON audit_log(created_at);

CREATE INDEX IF NOT EXISTS idx_sessions_user_id
    ON sessions(user_id);

CREATE INDEX IF NOT EXISTS idx_sessions_expires_at
    ON sessions(expires_at);

-- Reversal support: idempotent for existing databases
ALTER TABLE IF EXISTS transactions ADD COLUMN IF NOT EXISTS reversal_of UUID REFERENCES transactions(id);
ALTER TABLE IF EXISTS transactions ADD COLUMN IF NOT EXISTS reversed BOOLEAN NOT NULL DEFAULT false;

-- Unique index enforces idempotency: only one reversal row per original transaction.
CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_reversal_of
    ON transactions(reversal_of) WHERE reversal_of IS NOT NULL;
