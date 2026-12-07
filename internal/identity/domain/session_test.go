package domain_test

import (
	"testing"
	"time"

	"github.com/luiscazzullo/chat-server/internal/identity/domain"
)

func TestRefreshTokenRedeemable(t *testing.T) {
	issued := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	expires := issued.Add(30 * 24 * time.Hour)
	used := issued.Add(time.Hour)
	revoked := issued.Add(2 * time.Hour)

	tests := map[string]struct {
		usedAt    *time.Time
		revokedAt *time.Time
		now       time.Time
		want      error
	}{
		"unused token of an active Sesión": {
			now:  issued.Add(time.Minute),
			want: nil,
		},
		"just before it expires": {
			now:  expires.Add(-time.Nanosecond),
			want: nil,
		},
		"at the moment it expires": {
			now:  expires,
			want: domain.ErrInvalidRefreshToken,
		},
		"used token of an active Sesión is a reuse": {
			usedAt: &used,
			now:    issued.Add(3 * time.Hour),
			want:   domain.ErrRefreshTokenReused,
		},
		"used and expired token of an active Sesión is still a reuse": {
			usedAt: &used,
			now:    expires.Add(time.Hour),
			want:   domain.ErrRefreshTokenReused,
		},
		"unused token of a revoked Sesión": {
			revokedAt: &revoked,
			now:       issued.Add(3 * time.Hour),
			want:      domain.ErrInvalidRefreshToken,
		},
		"used token of a revoked Sesión is not a reuse again": {
			usedAt:    &used,
			revokedAt: &revoked,
			now:       issued.Add(3 * time.Hour),
			want:      domain.ErrInvalidRefreshToken,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			token := domain.RefreshToken{IssuedAt: issued, ExpiresAt: expires, UsedAt: tc.usedAt}
			session := domain.Session{CreatedAt: issued, RevokedAt: tc.revokedAt}

			// Compared by identity, not errors.Is: ErrRefreshTokenReused wraps
			// ErrInvalidRefreshToken, and the difference is what is under test.
			if got := token.Redeemable(session, tc.now); got != tc.want {
				t.Fatalf("Redeemable = %v, want %v", got, tc.want)
			}
		})
	}
}
