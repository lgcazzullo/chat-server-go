-- name: InsertFriendRequest :exec
INSERT INTO friend_requests (id, sender_id, recipient_id, status, created_at)
VALUES ($1, $2, $3, $4, $5);

-- name: LockPair :exec
-- Serializes every write on a pair of Usuarios until the transaction ends.
-- The key hashes the canonical pair, ordered here as well, so either order
-- of the arguments takes the same lock.
SELECT pg_advisory_xact_lock(
    hashtextextended(
        least(sqlc.arg(user_a)::uuid, sqlc.arg(user_b)::uuid)::text || ':' ||
        greatest(sqlc.arg(user_a)::uuid, sqlc.arg(user_b)::uuid)::text,
        0
    )
);

-- name: FindFriendRequest :one
SELECT id, sender_id, recipient_id, status, created_at
FROM friend_requests
WHERE id = $1;

-- name: FindOpenFriendRequestInPair :one
-- The pair's open Solicitud, in either direction; the UNIQUE index on the
-- canonical pair allows at most one. user_a < user_b.
SELECT id, sender_id, recipient_id, status, created_at
FROM friend_requests
WHERE least(sender_id, recipient_id) = sqlc.arg(user_a)::uuid
  AND greatest(sender_id, recipient_id) = sqlc.arg(user_b)::uuid;

-- name: DeleteFriendRequest :exec
DELETE FROM friend_requests WHERE id = $1;

-- name: RejectFriendRequest :exec
UPDATE friend_requests SET status = 'rejected' WHERE id = $1;

-- name: InsertFriendship :exec
INSERT INTO friendships (user_a, user_b, created_at)
VALUES ($1, $2, $3);

-- name: DeleteFriendship :execrows
DELETE FROM friendships WHERE user_a = $1 AND user_b = $2;

-- name: FriendshipExists :one
SELECT EXISTS (SELECT 1 FROM friendships WHERE user_a = $1 AND user_b = $2);

-- The three lists read newest first, by keyset: a page starts right after
-- the cursor (after_created_at, after_id), or at the top when it is null.

-- name: ListFriendships :many
-- The other Usuario of each Amistad of user_id. An Amistad is stored once,
-- with user_id on either side.
SELECT f.other_id, f.created_at
FROM (
    SELECT user_b AS other_id, created_at FROM friendships WHERE user_a = sqlc.arg(user_id)::uuid
    UNION ALL
    SELECT user_a AS other_id, created_at FROM friendships WHERE user_b = sqlc.arg(user_id)::uuid
) AS f
WHERE sqlc.narg(after_created_at)::timestamptz IS NULL
   OR (f.created_at, f.other_id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid)
ORDER BY f.created_at DESC, f.other_id DESC
LIMIT sqlc.arg(page_limit);

-- name: ListIncomingRequests :many
-- Only pending: a Solicitud its recipient rejected is no longer theirs to see.
SELECT id, sender_id, recipient_id, status, created_at
FROM friend_requests
WHERE recipient_id = sqlc.arg(recipient_id) AND status = 'pending'
  AND (sqlc.narg(after_created_at)::timestamptz IS NULL
       OR (created_at, id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(page_limit);

-- name: ListOutgoingRequests :many
-- Every open one, rejected included (Rechazo silencioso).
SELECT id, sender_id, recipient_id, status, created_at
FROM friend_requests
WHERE sender_id = sqlc.arg(sender_id)
  AND (sqlc.narg(after_created_at)::timestamptz IS NULL
       OR (created_at, id) < (sqlc.narg(after_created_at)::timestamptz, sqlc.narg(after_id)::uuid))
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg(page_limit);
