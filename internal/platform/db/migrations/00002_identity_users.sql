-- +goose Up
-- Email and username are stored already normalized to lower case by the
-- domain, so plain UNIQUE constraints enforce case-insensitive uniqueness.
CREATE TABLE users (
    id                uuid        PRIMARY KEY,
    email             text        NOT NULL,
    username          text        NOT NULL,
    password_hash     text        NOT NULL,
    email_verified_at timestamptz,
    status            text        NOT NULL,
    created_at        timestamptz NOT NULL,
    CONSTRAINT users_email_key UNIQUE (email),
    CONSTRAINT users_username_key UNIQUE (username),
    CONSTRAINT users_email_lower CHECK (email = lower(email)),
    CONSTRAINT users_username_lower CHECK (username = lower(username))
);

-- Single-use tokens mailed to a user (verification, and later recovery).
-- Only the SHA-256 of the token is stored.
CREATE TABLE one_time_tokens (
    token_hash bytea       PRIMARY KEY,
    user_id    uuid        NOT NULL REFERENCES users (id),
    purpose    text        NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz
);

CREATE INDEX one_time_tokens_user_purpose_idx ON one_time_tokens (user_id, purpose);

-- +goose Down
DROP TABLE one_time_tokens;
DROP TABLE users;
