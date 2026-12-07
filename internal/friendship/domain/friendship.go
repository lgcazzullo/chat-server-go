package domain

import (
	"bytes"
	"errors"
	"time"

	"github.com/luiscazzullo/chat-server/internal/shared"
)

var (
	// ErrRequestNotFound is a Solicitud the acting Usuario cannot act on: it
	// does not exist, is no longer open, or is not theirs to act on. All look
	// alike, so nothing is revealed about other people's Solicitudes.
	ErrRequestNotFound = errors.New("friend request not found")
	// ErrAlreadyFriends is a Solicitud to someone who is already a friend.
	ErrAlreadyFriends = errors.New("already friends")
	// ErrFriendNotFound is an Unfriend with someone who is not a friend of
	// the acting Usuario, whether or not they exist.
	ErrFriendNotFound = errors.New("friend not found")
)

// Pair is two distinct Usuarios in canonical order (A < B, as Postgres orders
// uuids), so a pair has one identity whoever names it first.
type Pair struct {
	A, B shared.UserID
}

// PairOf is the canonical Pair of x and y.
func PairOf(x, y shared.UserID) Pair {
	if bytes.Compare(x[:], y[:]) > 0 {
		x, y = y, x
	}
	return Pair{A: x, B: y}
}

// Other is the Usuario of the pair who is not u, one of the two.
func (p Pair) Other(u shared.UserID) shared.UserID {
	if p.A == u {
		return p.B
	}
	return p.A
}

// Friendship is an Amistad between the two Usuarios of Pair, formed at
// CreatedAt ("friends since").
type Friendship struct {
	Pair      Pair
	CreatedAt time.Time
}
