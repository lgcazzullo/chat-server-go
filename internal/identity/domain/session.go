package domain

import (
	"fmt"
	"time"

	"github.com/luiscazzullo/chat-server/internal/shared"
)

const (
	// AccessTokenTTL is how long an access token is accepted (ADR-0004).
	AccessTokenTTL = 15 * time.Minute
	// refreshTokenTTL is how long a refresh token lives unused.
	refreshTokenTTL = 30 * 24 * time.Hour
)

// Session is one device's authenticated access for a Usuario. Each login
// starts a new one, independent of the Usuario's other Sesiones.
type Session struct {
	ID        shared.SessionID
	UserID    shared.UserID
	CreatedAt time.Time
}

// RefreshToken is the stored side of an opaque refresh token: only its hash.
type RefreshToken struct {
	Hash      TokenHash
	SessionID shared.SessionID
	IssuedAt  time.Time
	ExpiresAt time.Time
}

// NewRefreshToken creates a random refresh token for sessionID. The plain
// value goes to the client; only the returned RefreshToken is stored.
func NewRefreshToken(sessionID shared.SessionID, now time.Time) (string, RefreshToken, error) {
	plain, err := newOpaqueToken()
	if err != nil {
		return "", RefreshToken{}, fmt.Errorf("refresh token: %w", err)
	}
	return plain, RefreshToken{
		Hash:      HashToken(plain),
		SessionID: sessionID,
		IssuedAt:  now,
		ExpiresAt: now.Add(refreshTokenTTL),
	}, nil
}
