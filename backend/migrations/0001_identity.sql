-- PostgreSQL schema for durable RubiDesk application identities.
-- Apply through a versioned migration runner; do not run against production
-- until the deployment database and backup policy are configured.

CREATE TABLE IF NOT EXISTS app_users (
    id              TEXT PRIMARY KEY,
    username        TEXT NOT NULL,
    username_key    TEXT NOT NULL UNIQUE,
    password_hash   TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    disabled_at     TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS app_sessions (
    token_digest    CHAR(64) PRIMARY KEY,
    user_id         TEXT NOT NULL REFERENCES app_users(id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at      TIMESTAMPTZ NOT NULL,
    revoked_at      TIMESTAMPTZ,
    last_used_at    TIMESTAMPTZ,
    CONSTRAINT app_sessions_expiry_after_creation
        CHECK (expires_at > created_at)
);

CREATE INDEX IF NOT EXISTS app_sessions_user_active_idx
    ON app_sessions (user_id, expires_at)
    WHERE revoked_at IS NULL;

CREATE INDEX IF NOT EXISTS app_users_active_username_idx
    ON app_users (username_key)
    WHERE disabled_at IS NULL;
