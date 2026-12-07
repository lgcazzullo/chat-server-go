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

-- name: DeleteFriendRequest :exec
DELETE FROM friend_requests WHERE id = $1;

-- name: InsertFriendship :exec
INSERT INTO friendships (user_a, user_b, created_at)
VALUES ($1, $2, $3);

-- name: FriendshipExists :one
SELECT EXISTS (SELECT 1 FROM friendships WHERE user_a = $1 AND user_b = $2);
