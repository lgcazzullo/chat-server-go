package app

import (
	"context"

	"github.com/luiscazzullo/chat-server/internal/friendship/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// Deps are the ports the Amistad use cases consume.
type Deps struct {
	Repo  FriendshipRepository
	Users UserDirectory
	Clock shared.Clock
	IDs   shared.IDGenerator
}

// Service exposes the Amistad use cases.
type Service struct{ d Deps }

func NewService(d Deps) *Service { return &Service{d: d} }

// SentRequest is a Solicitud as its sender sees it, with whom it went to.
type SentRequest struct {
	domain.FriendRequest
	To PublicProfile
}

// SendRequest sends a Solicitud de amistad from sender to the Usuario whose
// ID is rawRecipient. It returns domain.ErrInvalidUserID for a malformed ID,
// domain.ErrSelfRequest if it names sender, and domain.ErrUserNotFound, alike,
// if it names no Usuario or an unverified one (ADR-0006).
func (s *Service) SendRequest(ctx context.Context, sender shared.UserID, rawRecipient string) (SentRequest, error) {
	recipient, err := domain.ParseUserID(rawRecipient)
	if err != nil {
		return SentRequest{}, err
	}
	req, err := domain.NewFriendRequest(domain.NewRequestID(s.d.IDs), sender, recipient, s.d.Clock.Now())
	if err != nil {
		return SentRequest{}, err
	}
	verified, err := s.d.Users.IsVerifiedUser(ctx, recipient)
	if err != nil {
		return SentRequest{}, err
	}
	if !verified {
		return SentRequest{}, domain.ErrUserNotFound
	}
	profiles, err := s.d.Users.PublicProfiles(ctx, []shared.UserID{recipient})
	if err != nil {
		return SentRequest{}, err
	}
	to, ok := profiles[recipient]
	if !ok { // verified a moment ago, and Usuarios are never deleted
		return SentRequest{}, domain.ErrUserNotFound
	}
	if err := s.d.Repo.CreateRequest(ctx, req); err != nil {
		return SentRequest{}, err
	}
	return SentRequest{FriendRequest: req, To: to}, nil
}
