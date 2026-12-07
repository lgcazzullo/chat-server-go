// Package app holds the Amistad use cases and declares the ports they
// consume (ADR-0001); adapters and bootstrap satisfy them.
package app

import (
	"context"

	"github.com/luiscazzullo/chat-server/internal/friendship/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// FriendshipRepository stores Solicitudes de amistad and Amistades. Every
// write goes through InPair, so writes on one pair of Usuarios are serialized.
type FriendshipRepository interface {
	// FindRequest returns the open Solicitud id, if there is one. It takes no
	// lock: use it to learn the pair, then read it again inside InPair.
	FindRequest(ctx context.Context, id domain.RequestID) (domain.FriendRequest, bool, error)
	// InPair runs fn in one transaction holding the lock on pair, so no other
	// write on the pair runs until it ends. It commits if fn returns nil and
	// rolls back otherwise, returning fn's error as is.
	InPair(ctx context.Context, pair domain.Pair, fn func(PairTx) error) error

	// The lists read without a lock, newest first (by CreatedAt, then by
	// the Cursor's ID, both descending), returning at most limit items
	// that come after the cursor, or from the top when it is nil.

	// ListFriendships lists the Amistades of user; the Cursor's ID is the
	// other Usuario's.
	ListFriendships(ctx context.Context, user shared.UserID, after *domain.Cursor, limit int) ([]domain.Friendship, error)
	// ListIncoming lists the pending Solicitudes sent to recipient.
	ListIncoming(ctx context.Context, recipient shared.UserID, after *domain.Cursor, limit int) ([]domain.FriendRequest, error)
	// ListOutgoing lists the open Solicitudes sent by sender, rejected ones
	// included.
	ListOutgoing(ctx context.Context, sender shared.UserID, after *domain.Cursor, limit int) ([]domain.FriendRequest, error)
}

// PairTx is what a transaction holding the lock on one pair may do.
type PairTx interface {
	FindRequest(ctx context.Context, id domain.RequestID) (domain.FriendRequest, bool, error)
	// FindOpenRequest returns the locked pair's open Solicitud, in either
	// direction, if there is one.
	FindOpenRequest(ctx context.Context) (domain.FriendRequest, bool, error)
	// CreateRequest stores a new open Solicitud.
	CreateRequest(ctx context.Context, r domain.FriendRequest) error
	// DeleteRequest closes the open Solicitud id: accepting or cancelling it.
	DeleteRequest(ctx context.Context, id domain.RequestID) error
	// RejectRequest marks the open Solicitud id rejected; it stays open.
	RejectRequest(ctx context.Context, id domain.RequestID) error
	// AreFriends reports whether the locked pair is an Amistad.
	AreFriends(ctx context.Context) (bool, error)
	// CreateFriendship stores a new Amistad.
	CreateFriendship(ctx context.Context, f domain.Friendship) error
	// DeleteFriendship ends the locked pair's Amistad, reporting whether
	// there was one.
	DeleteFriendship(ctx context.Context) (bool, error)
}

// PublicProfile is what any Usuario may see of another.
type PublicProfile struct {
	ID       shared.UserID
	Username string
}

// UserDirectory is what Amistad needs to know about Usuarios, who belong to
// Identity. bootstrap satisfies it, so friendship never imports identity
// (ADR-0001).
type UserDirectory interface {
	// IsVerifiedUser reports whether id is a Usuario who verified its email.
	IsVerifiedUser(ctx context.Context, id shared.UserID) (bool, error)
	// PublicProfiles returns the profile of each Usuario in ids, keyed by
	// its ID, leaving out ids no Usuario has.
	PublicProfiles(ctx context.Context, ids []shared.UserID) (map[shared.UserID]PublicProfile, error)
}
