package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/luiscazzullo/chat-server/internal/identity/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// Deps are the ports the Identity use cases consume.
type Deps struct {
	Users        UserRepository
	Tokens       OneTimeTokenRepository
	Sessions     SessionRepository
	Hasher       PasswordHasher
	AccessTokens AccessTokenIssuer
	Mailer       Mailer
	RateLimiter  RateLimiter
	Events       shared.EventPublisher
	Clock        shared.Clock
	IDs          shared.IDGenerator
}

// Service exposes the Identity use cases.
type Service struct {
	d Deps
	// dummyHash is checked against when a login names an unknown email, so
	// that path costs the same hash as a known one (ADR-0005). It comes from
	// the same Hasher, so it has the same cost parameters as real hashes, and
	// it is computed up front so no login pays for creating it.
	dummyHash string
}

func NewService(ctx context.Context, d Deps) (*Service, error) {
	dummy, err := d.Hasher.Hash(ctx, "dummy password for unknown emails")
	if err != nil {
		return nil, fmt.Errorf("identity: dummy hash: %w", err)
	}
	return &Service{d: d, dummyHash: dummy}, nil
}

type RegisterInput struct {
	// ClientIP is who registers, for rate limiting.
	ClientIP string
	Email    string
	Username string
	Password string
}

// Register creates an unverified Usuario and mails a verification token. An
// email already in use gets the same outcome as a new one, so the caller
// cannot tell them apart; its owner is warned by mail instead (ADR-0005).
// Attempts are rate limited per client IP and per email.
func (s *Service) Register(ctx context.Context, in RegisterInput) error {
	email, username, err := parseRegistration(in)
	if err != nil {
		return err
	}
	if err := s.countAttempt(byIP(RateLimitRegister, in.ClientIP), byEmail(RateLimitRegister, email)); err != nil {
		return err
	}
	// Usernames are public, so saying one is taken reveals nothing (spec story 5).
	taken, err := s.d.Users.UsernameExists(ctx, username)
	if err != nil {
		return err
	}
	if taken {
		return domain.ErrUsernameTaken
	}
	// Hash before looking up the email, so the costliest step is shared by both
	// outcomes. They still differ by the insert transaction (see ticket 02).
	hash, err := s.d.Hasher.Hash(ctx, in.Password)
	if err != nil {
		return fmt.Errorf("register: hash password: %w", err)
	}
	if _, found, err := s.d.Users.FindByEmail(ctx, email); err != nil {
		return err
	} else if found {
		s.warnOwner(ctx, email)
		return nil
	}

	now := s.d.Clock.Now()
	user := domain.NewUser(shared.NewUserID(s.d.IDs), email, username, hash, now)
	plain, token, err := domain.NewOneTimeToken(user.ID, domain.PurposeVerifyEmail, now)
	if err != nil {
		return err
	}
	switch err := s.d.Users.Create(ctx, user, token); {
	case errors.Is(err, domain.ErrEmailTaken): // lost a race with a concurrent registration
		s.warnOwner(ctx, email)
		return nil
	case err != nil:
		return err
	}
	s.mailVerification(ctx, user.Email, plain)
	return nil
}

// parseRegistration validates every field, reporting all format problems at
// once; a reserved username is reported only when the input is otherwise valid.
func parseRegistration(in RegisterInput) (domain.Email, domain.Username, error) {
	fe := domain.FieldErrors{}
	email, err := domain.ParseEmail(in.Email)
	if err != nil {
		fe["email"] = err.Error()
	}
	username, usernameErr := domain.ParseUsername(in.Username)
	if usernameErr != nil && !errors.Is(usernameErr, domain.ErrUsernameReserved) {
		fe["username"] = usernameErr.Error()
	}
	if err := domain.ValidatePassword(in.Password); err != nil {
		fe["password"] = err.Error()
	}
	if err := fe.OrNil(); err != nil {
		return "", "", err
	}
	if usernameErr != nil {
		return "", "", usernameErr
	}
	return email, username, nil
}

// VerifyEmail consumes a verification token and marks its owner's email verified.
func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	if token == "" {
		return domain.ErrInvalidToken
	}
	return s.d.Users.VerifyEmail(ctx, domain.HashToken(token), s.d.Clock.Now())
}

// ResendVerification mails a fresh verification token, invalidating earlier
// ones, if email belongs to an unverified Usuario. The outcome is the same
// whether or not it does (ADR-0005). Attempts are rate limited per clientIP
// and per email.
func (s *Service) ResendVerification(ctx context.Context, clientIP, rawEmail string) error {
	email, err := domain.ParseEmail(rawEmail)
	if err != nil {
		return domain.FieldErrors{"email": err.Error()}
	}
	if err := s.countAttempt(byIP(RateLimitResendVerification, clientIP), byEmail(RateLimitResendVerification, email)); err != nil {
		return err
	}
	user, found, err := s.d.Users.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if !found || user.EmailVerified() {
		return nil
	}
	plain, token, err := domain.NewOneTimeToken(user.ID, domain.PurposeVerifyEmail, s.d.Clock.Now())
	if err != nil {
		return err
	}
	if err := s.d.Tokens.Replace(ctx, token); err != nil {
		return err
	}
	s.mailVerification(ctx, user.Email, plain)
	return nil
}

// ForgotPassword mails a recovery token to email, invalidating earlier ones,
// if it belongs to a Usuario, verified or not. The outcome is the same whether
// or not it does (ADR-0005). Attempts are rate limited per clientIP and per
// email.
func (s *Service) ForgotPassword(ctx context.Context, clientIP, rawEmail string) error {
	email, err := domain.ParseEmail(rawEmail)
	if err != nil {
		return domain.FieldErrors{"email": err.Error()}
	}
	if err := s.countAttempt(byIP(RateLimitForgotPassword, clientIP), byEmail(RateLimitForgotPassword, email)); err != nil {
		return err
	}
	user, found, err := s.d.Users.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	plain, token, err := domain.NewOneTimeToken(user.ID, domain.PurposeResetPassword, s.d.Clock.Now())
	if err != nil {
		return err
	}
	if err := s.d.Tokens.Replace(ctx, token); err != nil {
		return err
	}
	s.mailRecovery(ctx, user.Email, plain)
	return nil
}

// Mail is sent after the data it refers to is committed, so delivery is best
// effort: a failure is logged instead of turning a done request into a 500.
// The Usuario can ask again through resend-verification or forgot-password.
func (s *Service) mailVerification(ctx context.Context, to domain.Email, token string) {
	s.send(ctx, Mail{To: to.String(), Kind: MailVerifyEmail, Token: token})
}

func (s *Service) mailRecovery(ctx context.Context, to domain.Email, token string) {
	s.send(ctx, Mail{To: to.String(), Kind: MailResetPassword, Token: token})
}

func (s *Service) warnOwner(ctx context.Context, email domain.Email) {
	s.send(ctx, Mail{To: email.String(), Kind: MailRegistrationAttempt})
}

func (s *Service) send(ctx context.Context, m Mail) {
	if err := s.d.Mailer.Send(ctx, m); err != nil {
		slog.ErrorContext(ctx, "identity: mail not delivered", "kind", m.Kind, "err", err)
	}
}

// Tokens is what a login hands the client.
type Tokens struct {
	AccessToken  string
	RefreshToken string
	// ExpiresIn is how long AccessToken is accepted.
	ExpiresIn time.Duration
	SessionID shared.SessionID
}

// Login starts a new Sesión for a verified Usuario. An unknown email, a wrong
// password and an unverified email all fail with domain.ErrInvalidCredentials,
// after the same password hashing work (ADR-0005). Attempts are rate limited
// per clientIP and, failed ones only, per email: the email quota stops
// guessing a password, which a successful login is not.
func (s *Service) Login(ctx context.Context, clientIP, rawEmail, password string) (Tokens, error) {
	email, err := domain.ParseEmail(rawEmail)
	if err != nil {
		return Tokens{}, domain.FieldErrors{"email": err.Error()}
	}
	// The email's attempt is counted up front and refunded on success, so
	// concurrent guesses cannot all get through before the first one fails.
	emailKey := byEmail(RateLimitLogin, email)
	if err := s.countAttempt(byIP(RateLimitLogin, clientIP), emailKey); err != nil {
		return Tokens{}, err
	}
	// No account has a password outside the policy, so there is nothing to
	// hash. Skipping it depends only on the input, not on whether the email
	// exists, so it reveals nothing.
	if domain.ValidatePassword(password) != nil {
		return Tokens{}, domain.ErrInvalidCredentials
	}
	user, found, err := s.d.Users.FindByEmail(ctx, email)
	if err != nil {
		return Tokens{}, err
	}
	encoded := user.PasswordHash
	if !found {
		encoded = s.dummyHash
	}
	ok, err := s.d.Hasher.Verify(ctx, encoded, password)
	if err != nil {
		return Tokens{}, fmt.Errorf("login: verify password: %w", err)
	}
	if !found || !ok || !user.EmailVerified() {
		return Tokens{}, domain.ErrInvalidCredentials
	}

	now := s.d.Clock.Now()
	session := domain.Session{ID: shared.NewSessionID(s.d.IDs), UserID: user.ID, CreatedAt: now}
	plainRefresh, refresh, err := domain.NewRefreshToken(session.ID, now)
	if err != nil {
		return Tokens{}, err
	}
	if err := s.d.Sessions.Create(ctx, session, refresh, user.PasswordHash); err != nil {
		return Tokens{}, err
	}
	s.d.RateLimiter.Refund(s.d.Clock.Now(), emailKey)
	return s.tokensFor(session, plainRefresh, now)
}

// Refresh redeems a refresh token for a new pair in the same Sesión. The
// redeemed token stops working (rotation, ADR-0004). Presenting it again
// revokes the whole Sesión and publishes SessionRevoked; the caller only sees
// domain.ErrInvalidRefreshToken, like for any other unusable token.
func (s *Service) Refresh(ctx context.Context, refreshToken string) (Tokens, error) {
	if refreshToken == "" {
		return Tokens{}, domain.ErrInvalidRefreshToken
	}
	now := s.d.Clock.Now()
	var plainNext string
	session, err := s.d.Sessions.Rotate(ctx, domain.HashToken(refreshToken), now, func(session domain.Session) (domain.RefreshToken, error) {
		plain, next, err := domain.NewRefreshToken(session.ID, now)
		plainNext = plain
		return next, err
	})
	if errors.Is(err, domain.ErrRefreshTokenReused) {
		s.d.Events.Publish(ctx, shared.SessionRevoked{SessionID: session.ID, UserID: session.UserID})
	}
	if err != nil {
		return Tokens{}, err
	}
	return s.tokensFor(session, plainNext, now)
}

// Logout revokes the Sesión p acts through, so its refresh token stops
// working. p's access token is still accepted until it expires (ADR-0004).
// Logging out of an already revoked Sesión succeeds and changes nothing, so
// SessionRevoked is published once per Sesión.
func (s *Service) Logout(ctx context.Context, p Principal) error {
	revoked, err := s.d.Sessions.Revoke(ctx, p.UserID, p.SessionID, s.d.Clock.Now(), domain.RevokeReasonLogout)
	if err != nil {
		return err
	}
	if revoked {
		s.d.Events.Publish(ctx, shared.SessionRevoked{SessionID: p.SessionID, UserID: p.UserID})
	}
	return nil
}

// LogoutAll revokes every Sesión of the Usuario p acts for, p's own included.
// Their access tokens are still accepted until they expire (ADR-0004). Each
// Sesión it revokes publishes its own SessionRevoked; those already revoked
// were published when they were.
func (s *Service) LogoutAll(ctx context.Context, p Principal) error {
	revoked, err := s.d.Sessions.RevokeAll(ctx, p.UserID, s.d.Clock.Now(), domain.RevokeReasonLogoutAll)
	if err != nil {
		return err
	}
	s.publishRevoked(ctx, p.UserID, revoked)
	return nil
}

// ChangePassword replaces the password of the Usuario p acts for, who must
// present the current one, and revokes all its Sesiones, p's own included
// (ADR-0004), publishing SessionRevoked for each. Access tokens are still
// accepted until they expire. A wrong current password fails with
// domain.ErrInvalidCredentials, as does losing a race with a concurrent change.
func (s *Service) ChangePassword(ctx context.Context, p Principal, currentPassword, newPassword string) error {
	if err := domain.ValidatePassword(newPassword); err != nil {
		return domain.FieldErrors{"new_password": err.Error()}
	}
	user, err := s.GetMe(ctx, p)
	if err != nil {
		return err
	}
	ok, err := s.d.Hasher.Verify(ctx, user.PasswordHash, currentPassword)
	if err != nil {
		return fmt.Errorf("change password: verify password: %w", err)
	}
	if !ok {
		return domain.ErrInvalidCredentials
	}
	hash, err := s.d.Hasher.Hash(ctx, newPassword)
	if err != nil {
		return fmt.Errorf("change password: hash password: %w", err)
	}
	revoked, err := s.d.Users.ChangePassword(ctx, user.ID, user.PasswordHash, hash, s.d.Clock.Now())
	if err != nil {
		return err
	}
	s.publishRevoked(ctx, user.ID, revoked)
	return nil
}

// ResetPassword completes a Recuperación de password: it consumes the recovery
// token, sets newPassword, verifies the owner's email if it was not, and
// revokes all its Sesiones (ADR-0004), publishing SessionRevoked for each.
// An unknown, expired or used token fails with domain.ErrInvalidToken.
// Attempts are rate limited per clientIP, since each one costs a password
// hash before the token is checked.
func (s *Service) ResetPassword(ctx context.Context, clientIP, token, newPassword string) error {
	if err := domain.ValidatePassword(newPassword); err != nil {
		return domain.FieldErrors{"new_password": err.Error()}
	}
	if token == "" {
		return domain.ErrInvalidToken
	}
	if err := s.countAttempt(byIP(RateLimitResetPassword, clientIP)); err != nil {
		return err
	}
	hash, err := s.d.Hasher.Hash(ctx, newPassword)
	if err != nil {
		return fmt.Errorf("reset password: hash password: %w", err)
	}
	userID, revoked, err := s.d.Users.ResetPassword(ctx, domain.HashToken(token), hash, s.d.Clock.Now())
	if err != nil {
		return err
	}
	s.publishRevoked(ctx, userID, revoked)
	return nil
}

// publishRevoked publishes SessionRevoked for each of userID's Sesiones in ids,
// after the revocation has been committed.
func (s *Service) publishRevoked(ctx context.Context, userID shared.UserID, ids []shared.SessionID) {
	for _, id := range ids {
		s.d.Events.Publish(ctx, shared.SessionRevoked{SessionID: id, UserID: userID})
	}
}

// tokensFor pairs a refresh token of session with a new access token.
func (s *Service) tokensFor(session domain.Session, plainRefresh string, now time.Time) (Tokens, error) {
	access, err := s.d.AccessTokens.Issue(session.UserID, session.ID, now.Add(domain.AccessTokenTTL))
	if err != nil {
		return Tokens{}, fmt.Errorf("identity: issue access token: %w", err)
	}
	return Tokens{AccessToken: access, RefreshToken: plainRefresh, ExpiresIn: domain.AccessTokenTTL, SessionID: session.ID}, nil
}

// Principal is who an access token speaks for: a Usuario through one Sesión.
type Principal struct {
	UserID    shared.UserID
	SessionID shared.SessionID
}

// PublicProfile is what any Usuario with a Sesión may see of another: never
// the Email de acceso (ADR-0002). It holds only shared and built-in types, so
// a port another feature declares (ADR-0001) can be satisfied from it in
// bootstrap without that feature importing identity.
type PublicProfile struct {
	ID       shared.UserID
	Username string
}

// LookupByUsername resolves the Usuario whose Username is rawUsername,
// ignoring case. It returns domain.ErrUserNotFound if there is none,
// including when rawUsername is not a valid or is a reserved Username, since
// no Usuario can have one.
func (s *Service) LookupByUsername(ctx context.Context, rawUsername string) (PublicProfile, error) {
	username, err := domain.ParseUsername(rawUsername)
	if err != nil {
		return PublicProfile{}, domain.ErrUserNotFound
	}
	user, found, err := s.d.Users.FindByUsername(ctx, username)
	if err != nil {
		return PublicProfile{}, err
	}
	if !found {
		return PublicProfile{}, domain.ErrUserNotFound
	}
	return PublicProfile{ID: user.ID, Username: user.Username.String()}, nil
}

// IsVerifiedUser reports whether id is a Usuario who verified its email.
// Other features treat an unverified Usuario as one that does not exist
// (ADR-0006).
func (s *Service) IsVerifiedUser(ctx context.Context, id shared.UserID) (bool, error) {
	user, found, err := s.d.Users.FindByID(ctx, id)
	if err != nil {
		return false, err
	}
	return found && user.EmailVerified(), nil
}

// PublicProfiles returns the public profile of each Usuario in ids, keyed by
// its ID, leaving out ids no Usuario has.
func (s *Service) PublicProfiles(ctx context.Context, ids []shared.UserID) (map[shared.UserID]PublicProfile, error) {
	users, err := s.d.Users.FindByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	profiles := make(map[shared.UserID]PublicProfile, len(users))
	for _, u := range users {
		profiles[u.ID] = PublicProfile{ID: u.ID, Username: u.Username.String()}
	}
	return profiles, nil
}

// GetMe returns the Usuario p acts for.
func (s *Service) GetMe(ctx context.Context, p Principal) (domain.User, error) {
	user, found, err := s.d.Users.FindByID(ctx, p.UserID)
	if err != nil {
		return domain.User{}, err
	}
	if !found { // a validly signed token for a Usuario that no longer exists
		return domain.User{}, domain.ErrUnauthenticated
	}
	return user, nil
}
