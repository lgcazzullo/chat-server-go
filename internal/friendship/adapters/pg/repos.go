// Package pg implements the Amistad repository on Postgres. Queries live in
// queries.sql and are compiled by sqlc into sqlcgen (ADR-0012); this package
// translates between those rows and domain entities.
package pg

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/luiscazzullo/chat-server/internal/friendship/adapters/pg/sqlcgen"
	"github.com/luiscazzullo/chat-server/internal/friendship/app"
	"github.com/luiscazzullo/chat-server/internal/friendship/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

type FriendshipRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewFriendshipRepository(pool *pgxpool.Pool) *FriendshipRepository {
	return &FriendshipRepository{pool: pool, q: sqlcgen.New(pool)}
}

// FindRequest reads without a lock (see app.FriendshipRepository).
func (r *FriendshipRepository) FindRequest(ctx context.Context, id domain.RequestID) (domain.FriendRequest, bool, error) {
	return findRequest(ctx, r.q, id)
}

// InPair takes pg_advisory_xact_lock on a hash of the canonical pair, so the
// lock is released when the transaction ends, committed or not.
func (r *FriendshipRepository) InPair(ctx context.Context, pair domain.Pair, fn func(app.PairTx) error) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		if err := q.LockPair(ctx, sqlcgen.LockPairParams{UserA: userIDParam(pair.A), UserB: userIDParam(pair.B)}); err != nil {
			return fmt.Errorf("pg: lock pair: %w", err)
		}
		return fn(pairTx{q: q, pair: pair})
	})
}

// pairTx is app.PairTx on the transaction that holds the lock on pair.
type pairTx struct {
	q    *sqlcgen.Queries
	pair domain.Pair
}

func (t pairTx) FindRequest(ctx context.Context, id domain.RequestID) (domain.FriendRequest, bool, error) {
	return findRequest(ctx, t.q, id)
}

func (t pairTx) FindOpenRequest(ctx context.Context) (domain.FriendRequest, bool, error) {
	row, err := t.q.FindOpenFriendRequestInPair(ctx, sqlcgen.FindOpenFriendRequestInPairParams{
		UserA: userIDParam(t.pair.A),
		UserB: userIDParam(t.pair.B),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.FriendRequest{}, false, nil
	}
	if err != nil {
		return domain.FriendRequest{}, false, fmt.Errorf("pg: find open friend request in pair: %w", err)
	}
	return toRequest(row), true, nil
}

func (t pairTx) CreateRequest(ctx context.Context, req domain.FriendRequest) error {
	err := t.q.InsertFriendRequest(ctx, sqlcgen.InsertFriendRequestParams{
		ID:          requestIDParam(req.ID),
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

func (t pairTx) DeleteRequest(ctx context.Context, id domain.RequestID) error {
	if err := t.q.DeleteFriendRequest(ctx, requestIDParam(id)); err != nil {
		return fmt.Errorf("pg: delete friend request: %w", err)
	}
	return nil
}

func (t pairTx) RejectRequest(ctx context.Context, id domain.RequestID) error {
	if err := t.q.RejectFriendRequest(ctx, requestIDParam(id)); err != nil {
		return fmt.Errorf("pg: reject friend request: %w", err)
	}
	return nil
}

func (t pairTx) AreFriends(ctx context.Context) (bool, error) {
	exists, err := t.q.FriendshipExists(ctx, sqlcgen.FriendshipExistsParams{
		UserA: userIDParam(t.pair.A),
		UserB: userIDParam(t.pair.B),
	})
	if err != nil {
		return false, fmt.Errorf("pg: friendship exists: %w", err)
	}
	return exists, nil
}

func (t pairTx) CreateFriendship(ctx context.Context, f domain.Friendship) error {
	err := t.q.InsertFriendship(ctx, sqlcgen.InsertFriendshipParams{
		UserA:     userIDParam(f.Pair.A),
		UserB:     userIDParam(f.Pair.B),
		CreatedAt: pgtype.Timestamptz{Time: f.CreatedAt, Valid: true},
	})
	if err != nil {
		return fmt.Errorf("pg: create friendship: %w", err)
	}
	return nil
}

func (t pairTx) DeleteFriendship(ctx context.Context) (bool, error) {
	n, err := t.q.DeleteFriendship(ctx, sqlcgen.DeleteFriendshipParams{
		UserA: userIDParam(t.pair.A),
		UserB: userIDParam(t.pair.B),
	})
	if err != nil {
		return false, fmt.Errorf("pg: delete friendship: %w", err)
	}
	return n > 0, nil
}

// ListFriendships reads the Amistades of user, newest first, after the
// cursor if any.
func (r *FriendshipRepository) ListFriendships(ctx context.Context, user shared.UserID, after *domain.Cursor, limit int) ([]domain.Friendship, error) {
	afterAt, afterID := cursorParams(after)
	rows, err := r.q.ListFriendships(ctx, sqlcgen.ListFriendshipsParams{
		UserID:         userIDParam(user),
		AfterCreatedAt: afterAt,
		AfterID:        afterID,
		PageLimit:      int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("pg: list friendships: %w", err)
	}
	out := make([]domain.Friendship, len(rows))
	for i, row := range rows {
		out[i] = domain.Friendship{
			Pair:      domain.PairOf(user, shared.UserID(row.OtherID.Bytes)),
			CreatedAt: row.CreatedAt.Time,
		}
	}
	return out, nil
}

// ListIncoming reads the pending Solicitudes sent to recipient, newest
// first, after the cursor if any.
func (r *FriendshipRepository) ListIncoming(ctx context.Context, recipient shared.UserID, after *domain.Cursor, limit int) ([]domain.FriendRequest, error) {
	afterAt, afterID := cursorParams(after)
	rows, err := r.q.ListIncomingRequests(ctx, sqlcgen.ListIncomingRequestsParams{
		RecipientID:    userIDParam(recipient),
		AfterCreatedAt: afterAt,
		AfterID:        afterID,
		PageLimit:      int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("pg: list incoming friend requests: %w", err)
	}
	return toRequests(rows), nil
}

// ListOutgoing reads the open Solicitudes sent by sender, newest first,
// after the cursor if any.
func (r *FriendshipRepository) ListOutgoing(ctx context.Context, sender shared.UserID, after *domain.Cursor, limit int) ([]domain.FriendRequest, error) {
	afterAt, afterID := cursorParams(after)
	rows, err := r.q.ListOutgoingRequests(ctx, sqlcgen.ListOutgoingRequestsParams{
		SenderID:       userIDParam(sender),
		AfterCreatedAt: afterAt,
		AfterID:        afterID,
		PageLimit:      int32(limit),
	})
	if err != nil {
		return nil, fmt.Errorf("pg: list outgoing friend requests: %w", err)
	}
	return toRequests(rows), nil
}

// cursorParams are the keyset arguments of a list query: both null for the
// first page.
func cursorParams(after *domain.Cursor) (pgtype.Timestamptz, pgtype.UUID) {
	if after == nil {
		return pgtype.Timestamptz{}, pgtype.UUID{}
	}
	return pgtype.Timestamptz{Time: after.CreatedAt, Valid: true}, pgtype.UUID{Bytes: after.ID, Valid: true}
}

func toRequests(rows []sqlcgen.FriendRequest) []domain.FriendRequest {
	out := make([]domain.FriendRequest, len(rows))
	for i, row := range rows {
		out[i] = toRequest(row)
	}
	return out
}

func toRequest(row sqlcgen.FriendRequest) domain.FriendRequest {
	return domain.FriendRequest{
		ID:          domain.RequestID(row.ID.Bytes),
		SenderID:    shared.UserID(row.SenderID.Bytes),
		RecipientID: shared.UserID(row.RecipientID.Bytes),
		Status:      domain.RequestStatus(row.Status),
		CreatedAt:   row.CreatedAt.Time,
	}
}

func findRequest(ctx context.Context, q *sqlcgen.Queries, id domain.RequestID) (domain.FriendRequest, bool, error) {
	row, err := q.FindFriendRequest(ctx, requestIDParam(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.FriendRequest{}, false, nil
	}
	if err != nil {
		return domain.FriendRequest{}, false, fmt.Errorf("pg: find friend request: %w", err)
	}
	return toRequest(row), true, nil
}

func userIDParam(id shared.UserID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }

func requestIDParam(id domain.RequestID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }
