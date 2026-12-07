package app

import (
	"fmt"
	"time"

	"github.com/luiscazzullo/chat-server/internal/identity/domain"
)

// RateLimitedError is an attempt over its quota. RetryAfter says how long
// until the client may try again.
type RateLimitedError struct {
	RetryAfter time.Duration
}

func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("rate limited: retry after %s", e.RetryAfter)
}

// countAttempt counts an attempt at action by clientIP and naming email, or fails
// with *RateLimitedError if either is over its quota. Callers check it
// before looking email up, so the outcome cannot reveal whether it exists
// (ADR-0005).
func (s *Service) countAttempt(action RateLimitAction, clientIP string, email domain.Email) error {
	retryAfter, ok := s.d.RateLimiter.Allow(s.d.Clock.Now(),
		RateLimitKey{Action: action, Scope: RateLimitByIP, Value: clientIP},
		RateLimitKey{Action: action, Scope: RateLimitByEmail, Value: email.String()},
	)
	if !ok {
		return &RateLimitedError{RetryAfter: retryAfter}
	}
	return nil
}
