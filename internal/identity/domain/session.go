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
	// RevokedAt is set once the Sesión is revoked; nil while it is active.
	RevokedAt *time.Time
}

// RefreshToken is the stored side of an opaque refresh token: only its hash.
type RefreshToken struct {
	Hash      TokenHash
	SessionID shared.SessionID
	IssuedAt  time.Time
	ExpiresAt time.Time
	// UsedAt is set when the token is redeemed for a new pair; nil while unused.
	UsedAt *time.Time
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

// RevokeReason records why a Sesión was revoked.
type RevokeReason string

const (
	// RevokeReasonRefreshReuse records that one of the Sesión's refresh
	// tokens was presented twice.
	RevokeReasonRefreshReuse RevokeReason = "refresh_reuse"
	// RevokeReasonLogout records that the Usuario closed the Sesión.
	RevokeReasonLogout RevokeReason = "logout"
	// RevokeReasonLogoutAll records that the Usuario closed all its Sesiones
	// at once.
	RevokeReasonLogoutAll RevokeReason = "logout_all"
	// RevokeReasonPasswordChange records that the Usuario changed its
	// password, which ends all its Sesiones.
	RevokeReasonPasswordChange RevokeReason = "password_change"
	// RevokeReasonPasswordReset records that the Usuario defined a new
	// password through a Recuperación de password, which ends all its Sesiones.
	RevokeReasonPasswordReset RevokeReason = "password_reset"
)

// Redeemable reports why t, a refresh token of s, cannot be exchanged for a
// new pair at now, or nil if it can. A used token of an active Sesión is a
// reuse (ErrRefreshTokenReused); once the Sesión is revoked, every token of it
// is merely invalid, so a reuse is acted on only once.
func (t RefreshToken) Redeemable(s Session, now time.Time) error {
	switch {
	case s.RevokedAt != nil:
		return ErrInvalidRefreshToken
	case t.UsedAt != nil:
		return ErrRefreshTokenReused
	case !now.Before(t.ExpiresAt):
		return ErrInvalidRefreshToken
	}
	return nil
}
