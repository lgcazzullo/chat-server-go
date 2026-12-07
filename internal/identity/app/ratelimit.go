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

func byIP(action RateLimitAction, clientIP string) RateLimitKey {
	return RateLimitKey{Action: action, Scope: RateLimitByIP, Value: clientIP}
}

func byEmail(action RateLimitAction, email domain.Email) RateLimitKey {
	return RateLimitKey{Action: action, Scope: RateLimitByEmail, Value: email.String()}
}

// countAttempt counts an attempt against every key, or fails with
// *RateLimitedError if any of them is over its quota. Callers count before
// looking an email up, so the outcome cannot reveal whether it exists
// (ADR-0005).
func (s *Service) countAttempt(keys ...RateLimitKey) error {
	retryAfter, ok := s.d.RateLimiter.Allow(s.d.Clock.Now(), keys...)
	if !ok {
		return &RateLimitedError{RetryAfter: retryAfter}
	}
	return nil
}
