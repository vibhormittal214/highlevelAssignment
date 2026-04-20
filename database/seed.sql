-- BankFlow Seed Data
-- For local development only. Never run in production.
--
-- Test credentials:
--   User 1 (active):   email=alice@bankflow.com  password=password123  PAN=ABCDE1234F
--   User 2 (dormant):  email=bob@bankflow.com    password=password123  PAN=XYZAB5678G
--
-- The dormant account (bob) is used to test the branch-visit blocking logic at signup.
-- Attempting to sign up with PAN=XYZAB5678G should return 409 ACCOUNT_RESTRICTED.
--
-- Password hash below is bcrypt(cost=12) of "password123"

INSERT INTO users (id, full_name, email, password_hash, pan, aadhaar, signature)
VALUES
  (
    '11111111-1111-1111-1111-111111111111',
    'Alice Sharma',
    'alice@bankflow.com',
    '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj/RsHpYyKEm',
    'ABCDE1234F',
    '234567890123',
    'Alice Sharma'
  ),
  (
    '22222222-2222-2222-2222-222222222222',
    'Bob Kumar',
    'bob@bankflow.com',
    '$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj/RsHpYyKEm',
    'XYZAB5678G',
    '345678901234',
    'Bob Kumar'
  )
ON CONFLICT (email) DO NOTHING;

INSERT INTO accounts (id, user_id, account_number, balance, status)
VALUES
  (
    'aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa',
    '11111111-1111-1111-1111-111111111111',
    '000000000001',
    100000.00,
    'active'
  ),
  (
    'bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb',
    '22222222-2222-2222-2222-222222222222',
    '000000000002',
    0.00,
    'dormant'
  )
ON CONFLICT (account_number) DO NOTHING;
