// Package app holds the Identity use cases and declares the ports they
// consume (ADR-0001); adapters and bootstrap satisfy them.
package app

import (
	"context"
	"time"

	"github.com/luiscazzullo/chat-server/internal/identity/domain"
)

type UserRepository interface {
	// Create stores a new user together with its first verification token,
	// atomically. It returns domain.ErrEmailTaken or domain.ErrUsernameTaken
	// if either is already in use.
	Create(ctx context.Context, u domain.User, verification domain.OneTimeToken) error
	// FindByEmail reports found=false when no user has email.
	FindByEmail(ctx context.Context, email domain.Email) (u domain.User, found bool, err error)
	UsernameExists(ctx context.Context, username domain.Username) (bool, error)
	// VerifyEmail consumes the verification token with hash and marks its
	// owner's email verified, atomically. It returns domain.ErrInvalidToken if
	// no unused, unexpired verification token has that hash.
	VerifyEmail(ctx context.Context, hash domain.TokenHash, now time.Time) error
}

type OneTimeTokenRepository interface {
	// Replace stores t and discards every other token of the same user and purpose.
	Replace(ctx context.Context, t domain.OneTimeToken) error
}

type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
}

type MailKind string

const (
	MailVerifyEmail MailKind = "verify_email"
	// MailRegistrationAttempt warns an email's owner that someone tried to register with it.
	MailRegistrationAttempt MailKind = "registration_attempt"
)

// Mail is what the server asks to deliver. Token is set only for kinds that carry one.
type Mail struct {
	To    string
	Kind  MailKind
	Token string
}

type Mailer interface {
	Send(ctx context.Context, m Mail) error
}
