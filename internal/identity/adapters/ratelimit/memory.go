// Package ratelimit holds the v1 RateLimiter: fixed-window counters kept in
// memory, which is only correct while the server runs as a single instance
// (ADR-0010).
package ratelimit

import (
	"sync"
	"time"

	"github.com/luiscazzullo/chat-server/internal/identity/app"
	"github.com/luiscazzullo/chat-server/internal/platform/config"
)

// InMemory counts attempts per key in fixed windows: a key's window opens at
// its first attempt and its count starts over once the window has passed. A
// burst at the edge of two windows may get up to twice the limit through.
type InMemory struct {
	perIP, perEmail config.RateLimit

	mu      sync.Mutex
	windows map[app.RateLimitKey]window
	// sweepAt is when expired windows are next dropped, so keys that stop
	// trying do not stay in memory.
	sweepAt time.Time
}

type window struct {
	count   int
	resetAt time.Time
}

// New caps attempts per client IP at perIP and per email at perEmail. Both
// need a positive Limit and Window.
func New(perIP, perEmail config.RateLimit) *InMemory {
	return &InMemory{perIP: perIP, perEmail: perEmail, windows: map[app.RateLimitKey]window{}}
}

func (l *InMemory) rule(scope app.RateLimitScope) config.RateLimit {
	if scope == app.RateLimitByIP {
		return l.perIP
	}
	return l.perEmail
}

func (l *InMemory) Allow(now time.Time, keys ...app.RateLimitKey) (time.Duration, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.sweep(now)

	var retryAfter time.Duration
	denied := false
	for _, k := range keys {
		w, open := l.windows[k]
		if open && now.Before(w.resetAt) && w.count >= l.rule(k.Scope).Limit {
			denied = true
			retryAfter = max(retryAfter, w.resetAt.Sub(now))
		}
	}
	if denied {
		return retryAfter, false
	}

	for _, k := range keys {
		w, open := l.windows[k]
		if !open || !now.Before(w.resetAt) {
			w = window{resetAt: now.Add(l.rule(k.Scope).Window)}
		}
		w.count++
		l.windows[k] = w
	}
	return 0, true
}

func (l *InMemory) Refund(now time.Time, keys ...app.RateLimitKey) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range keys {
		if w, open := l.windows[k]; open && now.Before(w.resetAt) && w.count > 0 {
			w.count--
			l.windows[k] = w
		}
	}
}

// sweep drops expired windows at most once per longest rule window, so its
// cost is spread over the attempts made meanwhile.
func (l *InMemory) sweep(now time.Time) {
	if now.Before(l.sweepAt) {
		return
	}
	for k, w := range l.windows {
		if !now.Before(w.resetAt) {
			delete(l.windows, k)
		}
	}
	l.sweepAt = now.Add(max(l.perIP.Window, l.perEmail.Window))
}
