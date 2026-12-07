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
	// PageSize is how many items a page of a list holds; zero means
	// DefaultPageSize.
	PageSize int
}

// DefaultPageSize is how many items a page of a list holds by default.
const DefaultPageSize = 50

// Service exposes the Amistad use cases.
type Service struct{ d Deps }

func NewService(d Deps) *Service {
	if d.PageSize <= 0 {
		d.PageSize = DefaultPageSize
	}
	return &Service{d: d}
}

// SentRequest is a Solicitud as its sender sees it, with whom it went to.
type SentRequest struct {
	domain.FriendRequest
	To PublicProfile
}

// SendRequest sends a Solicitud de amistad from sender to the Usuario whose
// ID is rawRecipient. It returns domain.ErrInvalidUserID for a malformed ID,
// domain.ErrSelfRequest if it names sender, domain.ErrUserNotFound, alike,
// if it names no Usuario or an unverified one (ADR-0006), and
// domain.ErrAlreadyFriends if they are already friends.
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
	err = s.d.Repo.InPair(ctx, req.Pair(), func(tx PairTx) error {
		friends, err := tx.AreFriends(ctx)
		if err != nil {
			return err
		}
		if friends {
			return domain.ErrAlreadyFriends
		}
		return tx.CreateRequest(ctx, req)
	})
	if err != nil {
		return SentRequest{}, err
	}
	return SentRequest{FriendRequest: req, To: to}, nil
}

// FormedFriendship is an Amistad as one of its Usuarios sees it, with who the
// other one is.
type FormedFriendship struct {
	domain.Friendship
	User PublicProfile
}

// AcceptRequest accepts, on behalf of me, the Solicitud whose ID is rawID,
// which closes it and forms the Amistad with its sender. It returns
// domain.ErrRequestNotFound, alike, if rawID is malformed or names no open
// Solicitud, one not sent to me, or one I rejected (spec stories 12 and 13).
func (s *Service) AcceptRequest(ctx context.Context, me shared.UserID, rawID string) (FormedFriendship, error) {
	id, err := domain.ParseRequestID(rawID)
	if err != nil {
		return FormedFriendship{}, err
	}
	// Read once without the lock to learn the pair; the lock is per pair.
	found, ok, err := s.d.Repo.FindRequest(ctx, id)
	if err != nil {
		return FormedFriendship{}, err
	}
	if !ok {
		return FormedFriendship{}, domain.ErrRequestNotFound
	}
	if found.RecipientID != me {
		return FormedFriendship{}, domain.ErrRequestNotFound
	}
	// Before forming the Amistad, so a failure here does not leave it formed
	// with an error the client would retry into a 404. Usuarios are never
	// deleted, so the sender has a profile.
	profiles, err := s.d.Users.PublicProfiles(ctx, []shared.UserID{found.SenderID})
	if err != nil {
		return FormedFriendship{}, err
	}
	var formed domain.Friendship
	err = s.d.Repo.InPair(ctx, found.Pair(), func(tx PairTx) error {
		// Read again under the lock: it may have been closed meanwhile.
		req, ok, err := tx.FindRequest(ctx, id)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrRequestNotFound
		}
		if formed, err = req.Accept(me, s.d.Clock.Now()); err != nil {
			return err
		}
		if err := tx.DeleteRequest(ctx, id); err != nil {
			return err
		}
		return tx.CreateFriendship(ctx, formed)
	})
	if err != nil {
		return FormedFriendship{}, err
	}
	return FormedFriendship{Friendship: formed, User: profiles[found.SenderID]}, nil
}
