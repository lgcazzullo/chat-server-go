// Package app holds the Identity use cases and declares the ports they
// consume (ADR-0001); adapters and bootstrap satisfy them.
package app

import (
	"context"
	"time"

	"github.com/luiscazzullo/chat-server/internal/identity/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

type UserRepository interface {
	// Create stores a new user together with its first verification token,
	// atomically. It returns domain.ErrEmailTaken or domain.ErrUsernameTaken
	// if either is already in use.
	Create(ctx context.Context, u domain.User, verification domain.OneTimeToken) error
	// FindByEmail reports found=false when no user has email.
	FindByEmail(ctx context.Context, email domain.Email) (u domain.User, found bool, err error)
	// FindByID reports found=false when no user has id.
	FindByID(ctx context.Context, id shared.UserID) (u domain.User, found bool, err error)
	// FindByIDs returns the users with any of ids, in no particular order,
	// leaving out ids no user has.
	FindByIDs(ctx context.Context, ids []shared.UserID) ([]domain.User, error)
	// FindByUsername reports found=false when no user has username.
	FindByUsername(ctx context.Context, username domain.Username) (u domain.User, found bool, err error)
	UsernameExists(ctx context.Context, username domain.Username) (bool, error)
	// VerifyEmail consumes the verification token with hash and marks its
	// owner's email verified, atomically. It returns domain.ErrInvalidToken if
	// no unused, unexpired verification token has that hash.
	VerifyEmail(ctx context.Context, hash domain.TokenHash, now time.Time) error
	// ChangePassword replaces userID's password hash currentHash with newHash
	// and revokes every active Sesión of userID, atomically, returning the
	// Sesiones it revoked. It returns domain.ErrInvalidCredentials, and
	// changes nothing, if currentHash is no longer userID's hash. It revokes
	// here, and not through SessionRepository, so that no Sesión outlives the
	// password it was started with if one of the two writes fails.
	ChangePassword(ctx context.Context, userID shared.UserID, currentHash, newHash string, now time.Time) ([]shared.SessionID, error)
	// ResetPassword consumes the recovery token with hash, sets its owner's
	// password hash to newHash, marks its email verified and revokes every
	// active Sesión of it, atomically, returning the owner and the Sesiones
	// it revoked. It returns domain.ErrInvalidToken, and changes nothing, if
	// no unused, unexpired recovery token has that hash.
	ResetPassword(ctx context.Context, hash domain.TokenHash, newHash string, now time.Time) (shared.UserID, []shared.SessionID, error)
}

type OneTimeTokenRepository interface {
	// Replace stores t and discards every other token of the same user and purpose.
	Replace(ctx context.Context, t domain.OneTimeToken) error
}

type SessionRepository interface {
	// Create stores a new Sesión together with its first refresh token,
	// atomically, provided passwordHash, the hash the login verified, is
	// still its Usuario's. Otherwise it returns domain.ErrInvalidCredentials
	// and stores nothing: the password changed while the login was checking
	// it, and a Sesión started with it would escape that change's revocation.
	Create(ctx context.Context, s domain.Session, refresh domain.RefreshToken, passwordHash string) error
	// Rotate redeems the refresh token with hash presented: it marks it used
	// and stores the token next builds for its Sesión, atomically, and returns
	// the Sesión. If the token was already used, it revokes the Sesión instead
	// and returns it with domain.ErrRefreshTokenReused. Any other token that
	// RefreshToken.Redeemable rejects, or no token with that hash, returns
	// domain.ErrInvalidRefreshToken.
	Rotate(ctx context.Context, presented domain.TokenHash, now time.Time, next func(domain.Session) (domain.RefreshToken, error)) (domain.Session, error)
	// Revoke revokes Sesión id of userID with reason. It reports revoked=false,
	// and changes nothing, if that Sesión was already revoked or is not userID's.
	Revoke(ctx context.Context, userID shared.UserID, id shared.SessionID, now time.Time, reason domain.RevokeReason) (revoked bool, err error)
	// RevokeAll revokes every active Sesión of userID with reason and returns
	// the ones it revoked; Sesiones already revoked are left as they were.
	RevokeAll(ctx context.Context, userID shared.UserID, now time.Time, reason domain.RevokeReason) ([]shared.SessionID, error)
}

type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	// Verify reports whether password matches encoded, a value Hash returned.
	Verify(ctx context.Context, encoded, password string) (bool, error)
}

// AccessTokenIssuer signs the short-lived access tokens (ADR-0004). Checking
// them is not Identity's: every feature does it through httpx.RequireBearer.
type AccessTokenIssuer interface {
	Issue(userID shared.UserID, sessionID shared.SessionID, expiresAt time.Time) (string, error)
}

type MailKind string

const (
	MailVerifyEmail MailKind = "verify_email"
	// MailRegistrationAttempt warns an email's owner that someone tried to register with it.
	MailRegistrationAttempt MailKind = "registration_attempt"
	// MailResetPassword carries a token to define a new password (Recuperación de password).
	MailResetPassword MailKind = "reset_password"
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

// RateLimitScope is what an attempt is counted against.
type RateLimitScope string

const (
	RateLimitByIP    RateLimitScope = "ip"
	RateLimitByEmail RateLimitScope = "email"
)

// RateLimitAction is a flow whose attempts are rate limited. Each one has
// its own quotas.
type RateLimitAction string

const (
	RateLimitRegister           RateLimitAction = "register"
	RateLimitLogin              RateLimitAction = "login"
	RateLimitResendVerification RateLimitAction = "resend_verification"
	RateLimitForgotPassword     RateLimitAction = "forgot_password"
	RateLimitResetPassword      RateLimitAction = "reset_password"
)

// RateLimitKey names one quota: the attempts at Action by one client IP or
// one normalized email, as Scope says.
type RateLimitKey struct {
	Action RateLimitAction
	Scope  RateLimitScope
	Value  string
}

// RateLimiter caps attempts per key within a window, each Scope with its own
// threshold (ADR-0005). The v1 implementation is in-memory (ADR-0010).
type RateLimiter interface {
	// Allow counts one attempt at now against every key, if each one still
	// has quota, and reports ok. Otherwise it counts none and returns how
	// long until all of them have quota again.
	Allow(now time.Time, keys ...RateLimitKey) (retryAfter time.Duration, ok bool)
	// Refund takes back one attempt Allow counted against each key, if its
	// window is still open at now: for attempts that turned out not to count.
	Refund(now time.Time, keys ...RateLimitKey)
}
