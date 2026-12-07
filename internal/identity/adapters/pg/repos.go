// Package pg implements the Identity repositories on Postgres. Queries live in
// queries.sql and are compiled by sqlc into sqlcgen (ADR-0012); this package
// translates between those rows and domain entities.
package pg

//go:generate sqlc generate -f ../../../../sqlc.yaml

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/luiscazzullo/chat-server/internal/identity/adapters/pg/sqlcgen"
	"github.com/luiscazzullo/chat-server/internal/identity/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

const uniqueViolation = "23505"

type UserRepository struct {
	pool *pgxpool.Pool
	q    *sqlcgen.Queries
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool, q: sqlcgen.New(pool)}
}

func (r *UserRepository) Create(ctx context.Context, u domain.User, verification domain.OneTimeToken) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		if err := q.CreateUser(ctx, sqlcgen.CreateUserParams{
			ID:              userIDParam(u.ID),
			Email:           u.Email.String(),
			Username:        u.Username.String(),
			PasswordHash:    u.PasswordHash,
			EmailVerifiedAt: optionalTime(u.EmailVerifiedAt),
			Status:          string(u.Status),
			CreatedAt:       timeParam(u.CreatedAt),
		}); err != nil {
			return err
		}
		return insertOneTimeToken(ctx, q, verification)
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == uniqueViolation {
		switch pgErr.ConstraintName {
		case "users_email_key":
			return domain.ErrEmailTaken
		case "users_username_key":
			return domain.ErrUsernameTaken
		}
	}
	if err != nil {
		return fmt.Errorf("pg: create user: %w", err)
	}
	return nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email domain.Email) (domain.User, bool, error) {
	row, err := r.q.FindUserByEmail(ctx, email.String())
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, false, nil
	}
	if err != nil {
		return domain.User{}, false, fmt.Errorf("pg: find user by email: %w", err)
	}
	return toUser(row), true, nil
}

func (r *UserRepository) FindByID(ctx context.Context, id shared.UserID) (domain.User, bool, error) {
	row, err := r.q.FindUserByID(ctx, userIDParam(id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.User{}, false, nil
	}
	if err != nil {
		return domain.User{}, false, fmt.Errorf("pg: find user by id: %w", err)
	}
	return toUser(row), true, nil
}

func (r *UserRepository) UsernameExists(ctx context.Context, username domain.Username) (bool, error) {
	exists, err := r.q.UsernameExists(ctx, username.String())
	if err != nil {
		return false, fmt.Errorf("pg: username exists: %w", err)
	}
	return exists, nil
}

func (r *UserRepository) VerifyEmail(ctx context.Context, hash domain.TokenHash, now time.Time) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		id, err := q.ConsumeOneTimeToken(ctx, sqlcgen.ConsumeOneTimeTokenParams{
			Now:       timeParam(now),
			TokenHash: hash[:],
			Purpose:   string(domain.PurposeVerifyEmail),
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrInvalidToken
		}
		if err != nil {
			return err
		}
		return q.MarkEmailVerified(ctx, sqlcgen.MarkEmailVerifiedParams{VerifiedAt: timeParam(now), ID: id})
	})
	if err != nil && !errors.Is(err, domain.ErrInvalidToken) {
		return fmt.Errorf("pg: verify email: %w", err)
	}
	return err
}

func (r *UserRepository) ChangePassword(ctx context.Context, userID shared.UserID, currentHash, newHash string, now time.Time) ([]shared.SessionID, error) {
	var revoked []shared.SessionID
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		n, err := q.ReplacePasswordHash(ctx, sqlcgen.ReplacePasswordHashParams{
			NewHash:     newHash,
			ID:          userIDParam(userID),
			CurrentHash: currentHash,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return domain.ErrInvalidCredentials
		}
		revoked, err = revokeUserSessions(ctx, q, userID, now, domain.RevokeReasonPasswordChange)
		return err
	})
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		return nil, err
	case err != nil:
		return nil, fmt.Errorf("pg: change password: %w", err)
	}
	return revoked, nil
}

type OneTimeTokenRepository struct{ pool *pgxpool.Pool }

func NewOneTimeTokenRepository(pool *pgxpool.Pool) *OneTimeTokenRepository {
	return &OneTimeTokenRepository{pool: pool}
}

func (r *OneTimeTokenRepository) Replace(ctx context.Context, t domain.OneTimeToken) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		// Without the lock, two concurrent Replaces each delete before the
		// other inserts, and both new tokens survive.
		if err := q.LockUser(ctx, userIDParam(t.UserID)); err != nil {
			return err
		}
		if err := q.DeleteOneTimeTokens(ctx, sqlcgen.DeleteOneTimeTokensParams{UserID: userIDParam(t.UserID), Purpose: string(t.Purpose)}); err != nil {
			return err
		}
		return insertOneTimeToken(ctx, q, t)
	})
	if err != nil {
		return fmt.Errorf("pg: replace one-time token: %w", err)
	}
	return nil
}

type SessionRepository struct{ pool *pgxpool.Pool }

func NewSessionRepository(pool *pgxpool.Pool) *SessionRepository {
	return &SessionRepository{pool: pool}
}

func (r *SessionRepository) Create(ctx context.Context, s domain.Session, refresh domain.RefreshToken) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		if err := q.CreateSession(ctx, sqlcgen.CreateSessionParams{
			ID:        sessionIDParam(s.ID),
			UserID:    userIDParam(s.UserID),
			CreatedAt: timeParam(s.CreatedAt),
		}); err != nil {
			return err
		}
		return insertRefreshToken(ctx, q, refresh)
	})
	if err != nil {
		return fmt.Errorf("pg: create session: %w", err)
	}
	return nil
}

func (r *SessionRepository) Rotate(ctx context.Context, presented domain.TokenHash, now time.Time, next func(domain.Session) (domain.RefreshToken, error)) (domain.Session, error) {
	var (
		session domain.Session
		// reused is reported only after the transaction that revokes the
		// Sesión commits: an error returned inside it would roll it back.
		reused bool
	)
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		row, err := q.LockRefreshToken(ctx, presented[:])
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrInvalidRefreshToken
		}
		if err != nil {
			return err
		}
		session = domain.Session{
			ID:        shared.SessionID(row.SessionID.Bytes),
			UserID:    shared.UserID(row.UserID.Bytes),
			CreatedAt: row.SessionCreatedAt.Time,
			RevokedAt: optionalTimeValue(row.RevokedAt),
		}
		token := domain.RefreshToken{
			Hash:      presented,
			SessionID: session.ID,
			IssuedAt:  row.IssuedAt.Time,
			ExpiresAt: row.ExpiresAt.Time,
			UsedAt:    optionalTimeValue(row.UsedAt),
		}
		switch err := token.Redeemable(session, now); {
		case errors.Is(err, domain.ErrRefreshTokenReused):
			reused = true
			return q.RevokeSession(ctx, sqlcgen.RevokeSessionParams{
				ID:        sessionIDParam(session.ID),
				RevokedAt: timeParam(now),
				Reason:    textParam(domain.RevokeReasonRefreshReuse),
			})
		case err != nil:
			return err
		}
		replacement, err := next(session)
		if err != nil {
			return err
		}
		if err := q.MarkRefreshTokenUsed(ctx, sqlcgen.MarkRefreshTokenUsedParams{UsedAt: timeParam(now), TokenHash: presented[:]}); err != nil {
			return err
		}
		return insertRefreshToken(ctx, q, replacement)
	})
	switch {
	case errors.Is(err, domain.ErrInvalidRefreshToken):
		return domain.Session{}, err
	case err != nil:
		return domain.Session{}, fmt.Errorf("pg: rotate refresh token: %w", err)
	case reused:
		return session, domain.ErrRefreshTokenReused
	}
	return session, nil
}

func (r *SessionRepository) Revoke(ctx context.Context, userID shared.UserID, id shared.SessionID, now time.Time, reason string) (bool, error) {
	n, err := sqlcgen.New(r.pool).RevokeUserSession(ctx, sqlcgen.RevokeUserSessionParams{
		RevokedAt: timeParam(now),
		Reason:    textParam(reason),
		ID:        sessionIDParam(id),
		UserID:    userIDParam(userID),
	})
	if err != nil {
		return false, fmt.Errorf("pg: revoke session: %w", err)
	}
	return n > 0, nil
}

func (r *SessionRepository) RevokeAll(ctx context.Context, userID shared.UserID, now time.Time, reason string) ([]shared.SessionID, error) {
	ids, err := revokeUserSessions(ctx, sqlcgen.New(r.pool), userID, now, reason)
	if err != nil {
		return nil, fmt.Errorf("pg: revoke all sessions: %w", err)
	}
	return ids, nil
}

// revokeUserSessions revokes every active Sesión of userID and returns the
// ones it revoked.
func revokeUserSessions(ctx context.Context, q *sqlcgen.Queries, userID shared.UserID, now time.Time, reason string) ([]shared.SessionID, error) {
	rows, err := q.RevokeUserSessions(ctx, sqlcgen.RevokeUserSessionsParams{
		RevokedAt: timeParam(now),
		Reason:    textParam(reason),
		UserID:    userIDParam(userID),
	})
	if err != nil {
		return nil, err
	}
	ids := make([]shared.SessionID, len(rows))
	for i, row := range rows {
		ids[i] = shared.SessionID(row.Bytes)
	}
	return ids, nil
}

func insertRefreshToken(ctx context.Context, q *sqlcgen.Queries, t domain.RefreshToken) error {
	return q.InsertRefreshToken(ctx, sqlcgen.InsertRefreshTokenParams{
		TokenHash: t.Hash[:],
		SessionID: sessionIDParam(t.SessionID),
		IssuedAt:  timeParam(t.IssuedAt),
		ExpiresAt: timeParam(t.ExpiresAt),
	})
}

func insertOneTimeToken(ctx context.Context, q *sqlcgen.Queries, t domain.OneTimeToken) error {
	return q.InsertOneTimeToken(ctx, sqlcgen.InsertOneTimeTokenParams{
		TokenHash: t.Hash[:],
		UserID:    userIDParam(t.UserID),
		Purpose:   string(t.Purpose),
		ExpiresAt: timeParam(t.ExpiresAt),
	})
}

func toUser(row sqlcgen.User) domain.User {
	u := domain.User{
		ID:           shared.UserID(row.ID.Bytes),
		Email:        domain.Email(row.Email),
		Username:     domain.Username(row.Username),
		PasswordHash: row.PasswordHash,
		Status:       domain.UserStatus(row.Status),
		CreatedAt:    row.CreatedAt.Time,
	}
	u.EmailVerifiedAt = optionalTimeValue(row.EmailVerifiedAt)
	return u
}

func optionalTimeValue(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	v := t.Time
	return &v
}

func userIDParam(id shared.UserID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }

func sessionIDParam(id shared.SessionID) pgtype.UUID { return pgtype.UUID{Bytes: id, Valid: true} }

func textParam(s string) pgtype.Text { return pgtype.Text{String: s, Valid: true} }

func timeParam(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func optionalTime(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return timeParam(*t)
}
