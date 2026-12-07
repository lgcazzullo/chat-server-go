package shared

import (
	"context"
	"sync"
)

// Event is something that happened in one feature that others may react to
// without importing it (ADR-0001).
type Event interface {
	EventName() string
}

// SessionRevoked reports that a Sesión stopped being valid, whatever the
// cause, so whatever is attached to it (a WebSocket) can be closed (ADR-0007).
type SessionRevoked struct {
	SessionID SessionID
	UserID    UserID
}

func (SessionRevoked) EventName() string { return "session_revoked" }

// EventPublisher fans events out to whoever subscribed (ADR-0010). Publish
// is best effort: callers publish after their change is committed and do not
// undo it if delivery fails.
type EventPublisher interface {
	Publish(ctx context.Context, e Event)
}

// InMemoryEventBus delivers events to the subscribers of this process only,
// which is correct while the server runs as a single instance (ADR-0010).
// Delivery is synchronous, on the publisher's goroutine, in subscription
// order: a subscriber must not block, and hands slow work to its own goroutine.
type InMemoryEventBus struct {
	mu     sync.RWMutex
	nextID int
	subs   []subscription
}

type subscription struct {
	id int
	fn func(context.Context, Event)
}

func NewInMemoryEventBus() *InMemoryEventBus { return &InMemoryEventBus{} }

// Subscribe calls fn with every event published from now on, until the
// returned function is called.
func (b *InMemoryEventBus) Subscribe(fn func(context.Context, Event)) (unsubscribe func()) {
	b.mu.Lock()
	defer b.mu.Unlock()
	id := b.nextID
	b.nextID++
	b.subs = append(b.subs, subscription{id: id, fn: fn})
	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		for i, s := range b.subs {
			if s.id == id {
				b.subs = append(b.subs[:i:i], b.subs[i+1:]...)
				return
			}
		}
	}
}

func (b *InMemoryEventBus) Publish(ctx context.Context, e Event) {
	b.mu.RLock()
	subs := b.subs // a snapshot: Subscribe and unsubscribe never rewrite the elements it holds
	b.mu.RUnlock()
	for _, s := range subs {
		s.fn(ctx, e)
	}
}
