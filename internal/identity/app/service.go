package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/luiscazzullo/chat-server/internal/identity/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// Deps are the ports the Identity use cases consume.
type Deps struct {
	Users  UserRepository
	Tokens OneTimeTokenRepository
	Hasher PasswordHasher
	Mailer Mailer
	Clock  shared.Clock
	IDs    shared.IDGenerator
}

// Service exposes the Identity use cases.
type Service struct{ d Deps }

func NewService(d Deps) *Service { return &Service{d: d} }

type RegisterInput struct {
	Email    string
	Username string
	Password string
}

// Register creates an unverified Usuario and mails a verification token. An
// email already in use gets the same outcome as a new one, so the caller
// cannot tell them apart; its owner is warned by mail instead (ADR-0005).
func (s *Service) Register(ctx context.Context, in RegisterInput) error {
	email, username, err := parseRegistration(in)
	if err != nil {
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
// whether or not it does (ADR-0005).
func (s *Service) ResendVerification(ctx context.Context, rawEmail string) error {
	email, err := domain.ParseEmail(rawEmail)
	if err != nil {
		return domain.FieldErrors{"email": err.Error()}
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

// Mail is sent after the data it refers to is committed, so delivery is best
// effort: a failure is logged instead of turning a done request into a 500.
// The Usuario can recover through resend-verification.
func (s *Service) mailVerification(ctx context.Context, to domain.Email, token string) {
	s.send(ctx, Mail{To: to.String(), Kind: MailVerifyEmail, Token: token})
}

func (s *Service) warnOwner(ctx context.Context, email domain.Email) {
	s.send(ctx, Mail{To: email.String(), Kind: MailRegistrationAttempt})
}

func (s *Service) send(ctx context.Context, m Mail) {
	if err := s.d.Mailer.Send(ctx, m); err != nil {
		slog.ErrorContext(ctx, "identity: mail not delivered", "kind", m.Kind, "err", err)
	}
}
