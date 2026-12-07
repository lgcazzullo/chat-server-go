-- name: InsertFriendRequest :exec
INSERT INTO friend_requests (id, sender_id, recipient_id, status, created_at)
VALUES ($1, $2, $3, $4, $5);
