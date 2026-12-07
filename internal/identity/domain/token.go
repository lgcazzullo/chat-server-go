package domain

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/luiscazzullo/chat-server/internal/shared"
)

// TokenPurpose says what a one-time token proves. A new token invalidates
// the live ones of the same purpose for the same Usuario.
type TokenPurpose string

const (
	PurposeVerifyEmail   TokenPurpose = "verify_email"
	PurposeResetPassword TokenPurpose = "reset_password"
)

var tokenTTL = map[TokenPurpose]time.Duration{
	PurposeVerifyEmail:   24 * time.Hour,
	PurposeResetPassword: time.Hour,
}

// TokenHash is the SHA-256 of a token: the only form ever persisted.
type TokenHash [sha256.Size]byte

func HashToken(plain string) TokenHash { return sha256.Sum256([]byte(plain)) }

// OneTimeToken is the stored side of a single-use token mailed to a Usuario.
type OneTimeToken struct {
	Hash      TokenHash
	UserID    shared.UserID
	Purpose   TokenPurpose
	ExpiresAt time.Time
}

// NewOneTimeToken creates a random token for userID. The plain value goes in
// the mail; only the returned OneTimeToken (holding its hash) is stored.
func NewOneTimeToken(userID shared.UserID, purpose TokenPurpose, now time.Time) (string, OneTimeToken, error) {
	ttl, ok := tokenTTL[purpose]
	if !ok {
		return "", OneTimeToken{}, fmt.Errorf("one-time token: unknown purpose %q", purpose)
	}
	plain, err := newOpaqueToken()
	if err != nil {
		return "", OneTimeToken{}, fmt.Errorf("one-time token: %w", err)
	}
	return plain, OneTimeToken{
		Hash:      HashToken(plain),
		UserID:    userID,
		Purpose:   purpose,
		ExpiresAt: now.Add(ttl),
	}, nil
}

// newOpaqueToken returns 32 random bytes in base64url, the form of every
// opaque token (verification, recovery, refresh) handed to a client.
func newOpaqueToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
