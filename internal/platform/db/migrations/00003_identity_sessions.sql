-- +goose Up
-- A Sesión is one device's access (ADR-0004). revoked_at/revoke_reason are
-- set by logout, refresh reuse and password changes (later tickets).
CREATE TABLE sessions (
    id            uuid        PRIMARY KEY,
    user_id       uuid        NOT NULL REFERENCES users (id),
    created_at    timestamptz NOT NULL,
    revoked_at    timestamptz,
    revoke_reason text
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);

-- The refresh token family of each Sesión. Only the SHA-256 is stored; a
-- token presented again after used_at is set is a reuse.
CREATE TABLE refresh_tokens (
    token_hash bytea       PRIMARY KEY,
    session_id uuid        NOT NULL REFERENCES sessions (id),
    issued_at  timestamptz NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz
);

CREATE INDEX refresh_tokens_session_id_idx ON refresh_tokens (session_id);

-- +goose Down
DROP TABLE refresh_tokens;
DROP TABLE sessions;
