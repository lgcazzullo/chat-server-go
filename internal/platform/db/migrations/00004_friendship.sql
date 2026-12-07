-- +goose Up
-- Solicitudes de amistad and Amistades (ADR-0006). Users are referenced only
-- by ID, with no foreign key to users: features know each other only by ID
-- (ADR-0001), and friendship asks Identity whether a Usuario exists.

-- Only open Solicitudes are stored: accepting or cancelling one deletes it.
-- A rejected one stays, so its sender keeps seeing it pending (Rechazo
-- silencioso) and cannot send another while it exists.
CREATE TABLE friend_requests (
    id           uuid        PRIMARY KEY,
    sender_id    uuid        NOT NULL,
    recipient_id uuid        NOT NULL,
    status       text        NOT NULL,
    created_at   timestamptz NOT NULL,
    CONSTRAINT friend_requests_status CHECK (status IN ('pending', 'rejected')),
    CONSTRAINT friend_requests_not_self CHECK (sender_id <> recipient_id)
);

-- At most one open Solicitud per pair of Usuarios, whoever sent it.
CREATE UNIQUE INDEX friend_requests_pair_key
    ON friend_requests (least(sender_id, recipient_id), greatest(sender_id, recipient_id));

-- One row per Amistad, keyed by the canonical pair, so it exists only once.
-- created_at is "friends since"; an Unfriend deletes the row.
CREATE TABLE friendships (
    user_a     uuid        NOT NULL,
    user_b     uuid        NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (user_a, user_b),
    CONSTRAINT friendships_canonical CHECK (user_a < user_b)
);

-- +goose Down
DROP TABLE friendships;
DROP TABLE friend_requests;
