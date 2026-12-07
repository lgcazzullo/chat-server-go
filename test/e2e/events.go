package e2e

import (
	"context"
	"sync"
	"testing"

	"github.com/luiscazzullo/chat-server/internal/shared"
)

// EventRecorder is a test subscriber of the server's event bus: it keeps
// every event published, in order.
type EventRecorder struct {
	mu     sync.Mutex
	events []shared.Event
}

// Record subscribes to bus until the test ends.
func (r *EventRecorder) Record(t testing.TB, bus *shared.InMemoryEventBus) {
	t.Cleanup(bus.Subscribe(func(_ context.Context, e shared.Event) {
		r.mu.Lock()
		defer r.mu.Unlock()
		r.events = append(r.events, e)
	}))
}

// SessionsRevoked returns every SessionRevoked published, oldest first.
func (r *EventRecorder) SessionsRevoked() []shared.SessionRevoked {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []shared.SessionRevoked
	for _, e := range r.events {
		if sr, ok := e.(shared.SessionRevoked); ok {
			out = append(out, sr)
		}
	}
	return out
}

// Count returns how many events were published so far, of any kind.
func (r *EventRecorder) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.events)
}
