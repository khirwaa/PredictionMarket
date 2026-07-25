CREATE TABLE IF NOT EXISTS users (
    id             TEXT PRIMARY KEY,          -- "did:privy:abc123" from Privy
    email          TEXT,
    wallet_address TEXT,
    role           TEXT NOT NULL DEFAULT 'trader'
                        CHECK (role IN ('trader', 'admin')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);
