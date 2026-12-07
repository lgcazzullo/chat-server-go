// Package domain holds the Identity rules: who a Usuario is, what makes an
// Email de acceso, a Username or a password acceptable, and the one-time
// tokens that prove control of a mailbox. It imports no infrastructure.
package domain

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var (
	ErrUsernameReserved = errors.New("username is reserved")
	ErrUsernameTaken    = errors.New("username is taken")
	ErrEmailTaken       = errors.New("email is taken")
	// ErrInvalidToken covers a one-time token that does not exist, expired or was already used.
	ErrInvalidToken = errors.New("invalid token")
	// ErrInvalidCredentials covers an unknown email, a wrong password and an
	// unverified email alike, so a login cannot tell them apart (ADR-0005).
	ErrInvalidCredentials = errors.New("invalid credentials")
	// ErrInvalidRefreshToken covers a refresh token that does not exist,
	// expired, was already used or belongs to a revoked Sesión.
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
	// ErrRefreshTokenReused is an already used refresh token presented again:
	// a sign that it was copied, so its Sesión is revoked (ADR-0004). To the
	// client it is just another ErrInvalidRefreshToken.
	ErrRefreshTokenReused = fmt.Errorf("%w: already used", ErrInvalidRefreshToken)
	// ErrUserNotFound is a Username no Usuario has.
	ErrUserNotFound = errors.New("user not found")
	// ErrUnauthenticated is a validly signed access token whose Usuario no
	// longer exists. A missing, malformed or expired one never reaches Identity:
	// httpx.RequireBearer turns it away.
	ErrUnauthenticated = errors.New("unauthenticated")
)

// FieldErrors reports why each input field was rejected, keyed by field name.
type FieldErrors map[string]string

func (fe FieldErrors) Error() string {
	keys := make([]string, 0, len(fe))
	for k := range fe {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+": "+fe[k])
	}
	return "invalid input: " + strings.Join(parts, "; ")
}

// OrNil returns fe as an error, or nil when no field was rejected.
func (fe FieldErrors) OrNil() error {
	if len(fe) == 0 {
		return nil
	}
	return fe
}
