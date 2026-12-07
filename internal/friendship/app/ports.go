// Package app holds the Amistad use cases and declares the ports they
// consume (ADR-0001); adapters and bootstrap satisfy them.
package app

import (
	"context"

	"github.com/luiscazzullo/chat-server/internal/friendship/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// FriendshipRepository stores Solicitudes de amistad and Amistades.
type FriendshipRepository interface {
	// CreateRequest stores a new open Solicitud.
	CreateRequest(ctx context.Context, r domain.FriendRequest) error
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
