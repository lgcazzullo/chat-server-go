package domain

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrInvalidCursor is a cursor this server did not hand out.
var ErrInvalidCursor = errors.New("must be a cursor from a previous page")

// Cursor is where a page of a list ended: the position of its last item.
// Every list is ordered newest first, by CreatedAt and then by ID, both
// descending, so the next page starts right after (CreatedAt, ID).
type Cursor struct {
	CreatedAt time.Time
	// ID breaks ties between items created at the same instant: the
	// Solicitud's ID, or the friend's for an Amistad.
	ID uuid.UUID
}

// cursorLen is the decoded length: CreatedAt in Unix microseconds (the
// precision it is stored with), then ID.
const cursorLen = 8 + 16

var cursorEncoding = base64.RawURLEncoding.Strict()

// String is the opaque form handed to clients.
func (c Cursor) String() string {
	var b [cursorLen]byte
	binary.BigEndian.PutUint64(b[:8], uint64(c.CreatedAt.UnixMicro()))
	copy(b[8:], c.ID[:])
	return cursorEncoding.EncodeToString(b[:])
}

// ParseCursor reads a cursor handed out by String. It returns
// ErrInvalidCursor for anything else.
func ParseCursor(raw string) (Cursor, error) {
	b, err := cursorEncoding.DecodeString(raw)
	if err != nil || len(b) != cursorLen {
		return Cursor{}, ErrInvalidCursor
	}
	// Nothing listed predates 1970, and the rest of the int64 range, up to
	// year 294246, fits a Postgres timestamp; one before it would not.
	micros := int64(binary.BigEndian.Uint64(b[:8]))
	if micros < 0 {
		return Cursor{}, ErrInvalidCursor
	}
	var id uuid.UUID
	copy(id[:], b[8:])
	return Cursor{CreatedAt: time.UnixMicro(micros).UTC(), ID: id}, nil
}
