package app

import (
	"context"
	"time"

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

// SendOutcome is what sending a Solicitud did.
type SendOutcome int

const (
	// SendCreated created a new Solicitud.
	SendCreated SendOutcome = iota
	// SendResent found the one the sender already had open and answered it,
	// as pending, without creating another (spec story 5).
	SendResent
	// SendCrossed found one the other Usuario had open, pending or rejected,
	// and formed the Amistad instead (Solicitud cruzada, spec stories 6
	// and 7).
	SendCrossed
)

// SendResult is the outcome of sending a Solicitud: Request is set if it was
// created or resent, Friendship if it crossed.
type SendResult struct {
	Outcome    SendOutcome
	Request    SentRequest
	Friendship FormedFriendship
}

// SendRequest sends a Solicitud de amistad from sender to the Usuario whose
// ID is rawRecipient. If sender already has one open with them, it answers
// that one; if they have one open with sender, pending or rejected, it forms
// the Amistad instead (Solicitud cruzada). It returns
// domain.ErrInvalidUserID for a malformed ID, domain.ErrSelfRequest if it
// names sender, domain.ErrUserNotFound, alike, if it names no Usuario or an
// unverified one (ADR-0006), and domain.ErrAlreadyFriends if they are
// already friends.
func (s *Service) SendRequest(ctx context.Context, sender shared.UserID, rawRecipient string) (SendResult, error) {
	recipient, err := domain.ParseUserID(rawRecipient)
	if err != nil {
		return SendResult{}, err
	}
	now := s.d.Clock.Now()
	req, err := domain.NewFriendRequest(domain.NewRequestID(s.d.IDs), sender, recipient, now)
	if err != nil {
		return SendResult{}, err
	}
	verified, err := s.d.Users.IsVerifiedUser(ctx, recipient)
	if err != nil {
		return SendResult{}, err
	}
	if !verified {
		return SendResult{}, domain.ErrUserNotFound
	}
	profiles, err := s.d.Users.PublicProfiles(ctx, []shared.UserID{recipient})
	if err != nil {
		return SendResult{}, err
	}
	to, ok := profiles[recipient]
	if !ok { // verified a moment ago, and Usuarios are never deleted
		return SendResult{}, domain.ErrUserNotFound
	}
	var res SendResult
	err = s.d.Repo.InPair(ctx, req.Pair(), func(tx PairTx) error {
		res, err = sendInPair(ctx, tx, req, to, now)
		return err
	})
	if err != nil {
		return SendResult{}, err
	}
	return res, nil
}

// sendInPair is SendRequest under the lock on req's pair, now that no other
// write on the pair can interleave (spec story 27).
func sendInPair(ctx context.Context, tx PairTx, req domain.FriendRequest, to PublicProfile, now time.Time) (SendResult, error) {
	friends, err := tx.AreFriends(ctx)
	if err != nil {
		return SendResult{}, err
	}
	if friends {
		return SendResult{}, domain.ErrAlreadyFriends
	}
	open, ok, err := tx.FindOpenRequest(ctx)
	if err != nil {
		return SendResult{}, err
	}
	if !ok {
		if err := tx.CreateRequest(ctx, req); err != nil {
			return SendResult{}, err
		}
		return SendResult{Outcome: SendCreated, Request: SentRequest{FriendRequest: req, To: to}}, nil
	}
	formed, crossed := open.RequestedAgainBy(req.SenderID, now)
	if !crossed {
		return SendResult{Outcome: SendResent, Request: SentRequest{FriendRequest: open, To: to}}, nil
	}
	if err := tx.DeleteRequest(ctx, open.ID); err != nil {
		return SendResult{}, err
	}
	if err := tx.CreateFriendship(ctx, formed); err != nil {
		return SendResult{}, err
	}
	return SendResult{Outcome: SendCrossed, Friendship: FormedFriendship{Friendship: formed, User: to}}, nil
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
	found, err := s.findReceived(ctx, me, rawID)
	if err != nil {
		return FormedFriendship{}, err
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
		req, err := findAgain(ctx, tx, found.ID)
		if err != nil {
			return err
		}
		if formed, err = req.Accept(me, s.d.Clock.Now()); err != nil {
			return err
		}
		if err := tx.DeleteRequest(ctx, found.ID); err != nil {
			return err
		}
		return tx.CreateFriendship(ctx, formed)
	})
	if err != nil {
		return FormedFriendship{}, err
	}
	return FormedFriendship{Friendship: formed, User: profiles[found.SenderID]}, nil
}

// RejectRequest rejects, on behalf of me, the Solicitud whose ID is rawID. It
// stays open, so its sender keeps seeing it pending and is never told
// (Rechazo silencioso, ADR-0006). It returns domain.ErrRequestNotFound,
// alike, if rawID is malformed or names no open Solicitud, one not sent to
// me, or one I already rejected (spec stories 12 and 13).
func (s *Service) RejectRequest(ctx context.Context, me shared.UserID, rawID string) error {
	found, err := s.findReceived(ctx, me, rawID)
	if err != nil {
		return err
	}
	return s.d.Repo.InPair(ctx, found.Pair(), func(tx PairTx) error {
		req, err := findAgain(ctx, tx, found.ID)
		if err != nil {
			return err
		}
		if _, err := req.Reject(me); err != nil {
			return err
		}
		return tx.RejectRequest(ctx, req.ID)
	})
}

// CancelRequest cancels, on behalf of me, the Solicitud whose ID is rawID,
// which closes it, so I may request again (spec stories 14 and 15). Its
// recipient may have rejected it: to me it is pending all the same. It
// returns domain.ErrRequestNotFound, alike, if rawID is malformed or names
// no open Solicitud or one I did not send.
func (s *Service) CancelRequest(ctx context.Context, me shared.UserID, rawID string) error {
	found, err := s.findSent(ctx, me, rawID)
	if err != nil {
		return err
	}
	return s.d.Repo.InPair(ctx, found.Pair(), func(tx PairTx) error {
		req, err := findAgain(ctx, tx, found.ID)
		if err != nil {
			return err
		}
		if err := req.Cancel(me); err != nil {
			return err
		}
		return tx.DeleteRequest(ctx, req.ID)
	})
}

// Unfriend ends, on behalf of me, my Amistad with the Usuario whose ID is
// rawFriend, without telling them (ADR-0006); either of us may then request
// again (spec stories 20 and 21). It returns domain.ErrFriendNotFound, alike,
// if rawFriend is malformed, names me, or names no Usuario who is my friend
// (spec story 22).
func (s *Service) Unfriend(ctx context.Context, me shared.UserID, rawFriend string) error {
	friend, err := domain.ParseUserID(rawFriend)
	if err != nil || friend == me {
		return domain.ErrFriendNotFound
	}
	return s.d.Repo.InPair(ctx, domain.PairOf(me, friend), func(tx PairTx) error {
		ended, err := tx.DeleteFriendship(ctx)
		if err != nil {
			return err
		}
		if !ended {
			return domain.ErrFriendNotFound
		}
		return nil
	})
}

// findSent is findOpen for a Solicitud I sent.
func (s *Service) findSent(ctx context.Context, me shared.UserID, rawID string) (domain.FriendRequest, error) {
	return s.findOpen(ctx, rawID, func(r domain.FriendRequest) bool { return r.SenderID == me })
}

// findReceived is findOpen for a Solicitud sent to me.
func (s *Service) findReceived(ctx context.Context, me shared.UserID, rawID string) (domain.FriendRequest, error) {
	return s.findOpen(ctx, rawID, func(r domain.FriendRequest) bool { return r.RecipientID == me })
}

// findOpen reads, without the lock, the open Solicitud whose ID is rawID to
// learn its pair, since the lock is per pair. It returns
// domain.ErrRequestNotFound if rawID is malformed or names no open Solicitud
// that wanted accepts; the caller must read it again inside InPair,
// with findAgain.
func (s *Service) findOpen(ctx context.Context, rawID string, wanted func(domain.FriendRequest) bool) (domain.FriendRequest, error) {
	id, err := domain.ParseRequestID(rawID)
	if err != nil {
		return domain.FriendRequest{}, err
	}
	found, ok, err := s.d.Repo.FindRequest(ctx, id)
	if err != nil {
		return domain.FriendRequest{}, err
	}
	if !ok || !wanted(found) {
		return domain.FriendRequest{}, domain.ErrRequestNotFound
	}
	return found, nil
}

// findAgain reads the open Solicitud id under the pair's lock, since it may
// have been closed or changed since findOpen read it. It returns
// domain.ErrRequestNotFound if it is no longer open.
func findAgain(ctx context.Context, tx PairTx, id domain.RequestID) (domain.FriendRequest, error) {
	req, ok, err := tx.FindRequest(ctx, id)
	if err != nil {
		return domain.FriendRequest{}, err
	}
	if !ok {
		return domain.FriendRequest{}, domain.ErrRequestNotFound
	}
	return req, nil
}
