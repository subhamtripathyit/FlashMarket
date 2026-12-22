-- Each account gets a stable ID. The unique email identifies the account at sign-in.
CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_email_lowercase CHECK (email = lower(email))
);

-- Each row is one login session. PostgreSQL stores the token hash, account ID, and expiry.
CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    -- Deleting an account also removes its sessions through this foreign key.
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    CONSTRAINT sessions_expiry_after_creation CHECK (expires_at > created_at)
);

-- Support lookups by account. The expiry index supports queries that find expired sessions.
CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);
