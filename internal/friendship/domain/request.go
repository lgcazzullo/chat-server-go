// Package domain holds the Amistad rules: Solicitudes de amistad, Amistades
// and the transitions between them (ADR-0006). It imports no infrastructure,
// and refers to Usuarios only by shared.UserID (ADR-0001).
package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/luiscazzullo/chat-server/internal/shared"
)

var (
	// ErrInvalidUserID is a user ID that is not a well-formed UUID.
	ErrInvalidUserID = errors.New("must be a user id")
	// ErrSelfRequest is a Solicitud de amistad a Usuario sends to itself.
	ErrSelfRequest = errors.New("cannot send a friend request to yourself")
	// ErrUserNotFound is a Usuario that does not exist or has not verified its
	// email: for Amistad both are the same, since neither can be a friend
	// (ADR-0006).
	ErrUserNotFound = errors.New("user not found")
)

// RequestID identifies a Solicitud de amistad.
type RequestID uuid.UUID

func NewRequestID(g shared.IDGenerator) RequestID { return RequestID(g.NewID()) }

func (id RequestID) String() string { return uuid.UUID(id).String() }

// RequestStatus is where an open Solicitud stands. Accepting and cancelling
// close it, so they are not statuses.
type RequestStatus string

const (
	RequestPending RequestStatus = "pending"
	// RequestRejected is known only to the recipient: its sender keeps seeing
	// it pending (Rechazo silencioso).
	RequestRejected RequestStatus = "rejected"
)

// FriendRequest is an open Solicitud de amistad. It is only the request: it
// carries no text, so it cannot be used to write to someone who has not
// consented (spec story 8).
type FriendRequest struct {
	ID          RequestID
	SenderID    shared.UserID
	RecipientID shared.UserID
	Status      RequestStatus
	CreatedAt   time.Time
}

// ParseUserID reads the ID of the Usuario a request names.
func ParseUserID(raw string) (shared.UserID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return shared.UserID{}, ErrInvalidUserID
	}
	return shared.UserID(id), nil
}

// NewFriendRequest is a pending Solicitud from sender to recipient, sent at
// now. It returns ErrSelfRequest if they are the same Usuario.
func NewFriendRequest(id RequestID, sender, recipient shared.UserID, now time.Time) (FriendRequest, error) {
	if sender == recipient {
		return FriendRequest{}, ErrSelfRequest
	}
	return FriendRequest{
		ID:          id,
		SenderID:    sender,
		RecipientID: recipient,
		Status:      RequestPending,
		// The precision it is stored with, so it reads back the same.
		CreatedAt: now.Truncate(time.Microsecond),
	}, nil
}

// ParseRequestID reads the ID of a Solicitud. A malformed one names no
// Solicitud, so it is ErrRequestNotFound.
func ParseRequestID(raw string) (RequestID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return RequestID{}, ErrRequestNotFound
	}
	return RequestID(id), nil
}

// Pair is the canonical pair of the Solicitud's sender and recipient.
func (r FriendRequest) Pair() Pair { return PairOf(r.SenderID, r.RecipientID) }

// Accept lets by accept the Solicitud at now, which closes it and forms the
// Amistad. Only its recipient may accept it, and only while it is pending: a
// rejected one is closed for them (spec stories 12 and 13).
func (r FriendRequest) Accept(by shared.UserID, now time.Time) (Friendship, error) {
	if by != r.RecipientID || r.Status != RequestPending {
		return Friendship{}, ErrRequestNotFound
	}
	return Friendship{Pair: r.Pair(), CreatedAt: now.Truncate(time.Microsecond)}, nil
}

// Reject lets by reject the Solicitud, which leaves it open but rejected:
// gone for its recipient, still pending for its sender (Rechazo silencioso).
// Only its recipient may reject it, and only while it is pending (spec
// stories 12 and 13).
func (r FriendRequest) Reject(by shared.UserID) (FriendRequest, error) {
	if by != r.RecipientID || r.Status != RequestPending {
		return FriendRequest{}, ErrRequestNotFound
	}
	r.Status = RequestRejected
	return r, nil
}

// Cancel lets by cancel the Solicitud, which closes it, so its sender may
// request again (ADR-0006: cancelling erases a rejection). Only its sender
// may cancel it, whether pending or rejected, since to them it is always
// pending (spec story 14).
func (r FriendRequest) Cancel(by shared.UserID) error {
	if by != r.SenderID {
		return ErrRequestNotFound
	}
	return nil
}

// RequestedAgainBy is what by, one of r's Usuarios, sending a Solicitud to
// the other does while r is open. From r's sender it is a resend: crossed is
// false and r stands as is (spec story 5). From its recipient, whether r is
// pending or they rejected it, it is a Solicitud cruzada: crossed is true,
// and r closes and forms the Amistad at now (spec stories 6 and 7;
// ADR-0006).
func (r FriendRequest) RequestedAgainBy(by shared.UserID, now time.Time) (formed Friendship, crossed bool) {
	if by != r.RecipientID {
		return Friendship{}, false
	}
	return Friendship{Pair: r.Pair(), CreatedAt: now.Truncate(time.Microsecond)}, true
}
