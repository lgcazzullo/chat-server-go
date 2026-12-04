package domain

import (
	"time"

	"github.com/luiscazzullo/chat-server/internal/shared"
)

type UserStatus string

// StatusActive is the only status in v1; the field exists for a future account deletion (ADR-0002).
const StatusActive UserStatus = "active"

type User struct {
	ID              shared.UserID
	Email           Email
	Username        Username
	PasswordHash    string
	EmailVerifiedAt *time.Time
	Status          UserStatus
	CreatedAt       time.Time
}

func NewUser(id shared.UserID, email Email, username Username, passwordHash string, now time.Time) User {
	return User{
		ID:           id,
		Email:        email,
		Username:     username,
		PasswordHash: passwordHash,
		Status:       StatusActive,
		CreatedAt:    now,
	}
}

func (u User) EmailVerified() bool { return u.EmailVerifiedAt != nil }
