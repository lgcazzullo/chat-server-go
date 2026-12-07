-- name: CreateUser :exec
INSERT INTO users (id, email, username, password_hash, email_verified_at, status, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: FindUserByEmail :one
SELECT id, email, username, password_hash, email_verified_at, status, created_at
FROM users
WHERE email = $1;

-- name: FindUserByID :one
SELECT id, email, username, password_hash, email_verified_at, status, created_at
FROM users
WHERE id = $1;

-- name: UsernameExists :one
SELECT EXISTS (SELECT 1 FROM users WHERE username = $1);

-- name: MarkEmailVerified :exec
UPDATE users
SET email_verified_at = COALESCE(email_verified_at, sqlc.arg(verified_at))
WHERE id = sqlc.arg(id);

-- name: DeleteOneTimeTokens :exec
DELETE FROM one_time_tokens
WHERE user_id = $1 AND purpose = $2;

-- name: InsertOneTimeToken :exec
INSERT INTO one_time_tokens (token_hash, user_id, purpose, expires_at)
VALUES ($1, $2, $3, $4);

-- name: ConsumeOneTimeToken :one
UPDATE one_time_tokens
SET used_at = sqlc.arg(now)
WHERE token_hash = sqlc.arg(token_hash)
  AND purpose = sqlc.arg(purpose)
  AND used_at IS NULL
  AND expires_at > sqlc.arg(now)
RETURNING user_id;

-- name: LockUser :exec
-- Serializes writers of one user's rows until the transaction ends.
SELECT 1 FROM users WHERE id = $1 FOR UPDATE;

-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, created_at)
VALUES ($1, $2, $3);

-- name: InsertRefreshToken :exec
INSERT INTO refresh_tokens (token_hash, session_id, issued_at, expires_at)
VALUES ($1, $2, $3, $4);
