// Package pg implements the Amistad repository on Postgres. Queries live in
// queries.sql and are compiled by sqlc into sqlcgen (ADR-0012); this package
// translates between those rows and domain entities.
package pg

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/luiscazzullo/chat-server/internal/friendship/adapters/pg/sqlcgen"
	"github.com/luiscazzullo/chat-server/internal/friendship/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

type FriendshipRepository struct {
	q *sqlcgen.Queries
}

func NewFriendshipRepository(pool *pgxpool.Pool) *FriendshipRepository {
	return &FriendshipRepository{q: sqlcgen.New(pool)}
}

func (r *FriendshipRepository) CreateRequest(ctx context.Context, req domain.FriendRequest) error {
	err := r.q.InsertFriendRequest(ctx, sqlcgen.InsertFriendRequestParams{
		ID:          pgtype.UUID{Bytes: req.ID, Valid: true},
		SenderID:    userIDParam(req.SenderID),
		RecipientID: userIDParam(req.RecipientID),
		Status:      string(req.Status),
		CreatedAt:   pgtype.Timestamptz{Time: req.CreatedAt, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("pg: create friend request: %w", err)
	}
	return nil
}

func userIDParam(id shared.UserID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }
