-- +goose Up
-- Indexes for the three Amistad lists, each read newest first by keyset
-- (created_at, then id or the friend's id).

-- Solicitudes recibidas: only the pending ones are listed.
CREATE INDEX friend_requests_incoming_idx
    ON friend_requests (recipient_id, created_at, id)
    WHERE status = 'pending';

-- Solicitudes enviadas: every open one, rejected included.
CREATE INDEX friend_requests_outgoing_idx
    ON friend_requests (sender_id, created_at, id);

-- An Amistad is stored once, so a Usuario's are found on either side.
CREATE INDEX friendships_user_a_idx ON friendships (user_a, created_at, user_b);
CREATE INDEX friendships_user_b_idx ON friendships (user_b, created_at, user_a);

-- +goose Down
DROP INDEX friendships_user_b_idx;
DROP INDEX friendships_user_a_idx;
DROP INDEX friend_requests_outgoing_idx;
DROP INDEX friend_requests_incoming_idx;
