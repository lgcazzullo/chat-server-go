// Package jwt signs and verifies the access tokens: HS256 JWTs whose claims
// are sub (UserID), sid (SessionID) and exp (ADR-0004).
package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/luiscazzullo/chat-server/internal/shared"
)

// MinSecretLength is the shortest secret accepted: HS256 wants a key at
// least as long as its 256-bit output.
const MinSecretLength = 32

type claims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

type Issuer struct{ secret []byte }

func New(secret []byte) (*Issuer, error) {
	if len(secret) < MinSecretLength {
		return nil, fmt.Errorf("jwt: secret must be at least %d bytes", MinSecretLength)
	}
	return &Issuer{secret: secret}, nil
}

func (i *Issuer) Issue(userID shared.UserID, sessionID shared.SessionID, expiresAt time.Time) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		SessionID: sessionID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	})
	signed, err := t.SignedString(i.secret)
	if err != nil {
		return "", fmt.Errorf("jwt: sign: %w", err)
	}
	return signed, nil
}

var errInvalidClaims = errors.New("jwt: invalid sub or sid")

// Verify checks the signature, the algorithm and that the token has not
// expired at now.
func (i *Issuer) Verify(token string, now time.Time) (shared.UserID, shared.SessionID, error) {
	var c claims
	_, err := jwt.ParseWithClaims(token, &c, func(*jwt.Token) (any, error) { return i.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), // no alg confusion
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil {
		return shared.UserID{}, shared.SessionID{}, fmt.Errorf("jwt: %w", err)
	}
	uid, err := uuid.Parse(c.Subject)
	if err != nil {
		return shared.UserID{}, shared.SessionID{}, errInvalidClaims
	}
	sid, err := uuid.Parse(c.SessionID)
	if err != nil {
		return shared.UserID{}, shared.SessionID{}, errInvalidClaims
	}
	return shared.UserID(uid), shared.SessionID(sid), nil
}
