package shared

import "github.com/google/uuid"

// IDGenerator is the only source of new entity identifiers, so tests can make
// them predictable if they ever need to.
type IDGenerator interface {
	NewID() uuid.UUID
}

// UUIDv7Generator creates time-ordered UUIDv7 identifiers (ADR-0002).
type UUIDv7Generator struct{}

func (UUIDv7Generator) NewID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

// UserID identifies a Usuario. Features refer to each other's users only by it.
type UserID uuid.UUID

func NewUserID(g IDGenerator) UserID { return UserID(g.NewID()) }

func (id UserID) String() string { return uuid.UUID(id).String() }

// SessionID identifies a Sesión: one device's authenticated access.
type SessionID uuid.UUID

func NewSessionID(g IDGenerator) SessionID { return SessionID(g.NewID()) }

func (id SessionID) String() string { return uuid.UUID(id).String() }
