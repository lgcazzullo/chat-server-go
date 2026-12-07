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

-- name: FindUsersByIDs :many
SELECT id, email, username, password_hash, email_verified_at, status, created_at
FROM users
WHERE id = ANY(sqlc.arg(ids)::uuid[]);

-- name: FindUserByUsername :one
SELECT id, email, username, password_hash, email_verified_at, status, created_at
FROM users
WHERE username = $1;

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

-- name: FindOneTimeTokenOwner :one
-- Unlocked: only says whose user row to lock before consuming the token.
SELECT user_id FROM one_time_tokens
WHERE token_hash = sqlc.arg(token_hash) AND purpose = sqlc.arg(purpose);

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

-- name: LockUserWithPasswordHash :one
-- Share-locks a Usuario's row only if password_hash is still its hash, so a
-- concurrent change or reset of the password waits for the transaction.
SELECT 1 FROM users
WHERE id = sqlc.arg(id) AND password_hash = sqlc.arg(password_hash)
FOR SHARE;

-- name: CreateSession :exec
INSERT INTO sessions (id, user_id, created_at)
VALUES ($1, $2, $3);

-- name: InsertRefreshToken :exec
INSERT INTO refresh_tokens (token_hash, session_id, issued_at, expires_at)
VALUES ($1, $2, $3, $4);

-- name: LockRefreshToken :one
-- Locks the token and its Sesión until the transaction ends, so concurrent
-- redemptions of one token, or of one Sesión's tokens, run one at a time.
SELECT rt.session_id, rt.issued_at, rt.expires_at, rt.used_at,
       s.user_id, s.created_at AS session_created_at, s.revoked_at
FROM refresh_tokens rt
JOIN sessions s ON s.id = rt.session_id
WHERE rt.token_hash = $1
FOR UPDATE;

-- name: MarkRefreshTokenUsed :exec
UPDATE refresh_tokens
SET used_at = sqlc.arg(used_at)
WHERE token_hash = sqlc.arg(token_hash);

-- name: RevokeSession :exec
UPDATE sessions
SET revoked_at = sqlc.arg(revoked_at), revoke_reason = sqlc.arg(reason)
WHERE id = sqlc.arg(id) AND revoked_at IS NULL;

-- name: RevokeUserSession :execrows
-- Revokes one active Sesión of a Usuario; 0 rows if it was already revoked.
UPDATE sessions
SET revoked_at = sqlc.arg(revoked_at), revoke_reason = sqlc.arg(reason)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id) AND revoked_at IS NULL;

-- name: RevokeUserSessions :many
-- Revokes every active Sesión of a Usuario and returns the ones it revoked.
UPDATE sessions
SET revoked_at = sqlc.arg(revoked_at), revoke_reason = sqlc.arg(reason)
WHERE user_id = sqlc.arg(user_id) AND revoked_at IS NULL
RETURNING id;

-- name: ReplacePasswordHash :execrows
-- Sets a Usuario's password hash only if it is still current: 0 rows if a
-- concurrent change already replaced it.
UPDATE users
SET password_hash = sqlc.arg(new_hash)
WHERE id = sqlc.arg(id) AND password_hash = sqlc.arg(current_hash);

-- name: SetPasswordHash :exec
-- Sets a Usuario's password hash whatever it was, for a recovery, which does
-- not know the current password.
UPDATE users
SET password_hash = sqlc.arg(new_hash)
WHERE id = sqlc.arg(id);
