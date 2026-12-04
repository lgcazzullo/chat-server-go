package e2e_test

import (
	"testing"

	"github.com/luiscazzullo/chat-server/test/e2e"
)

// Each test must get its own database: a marker written by one parallel test
// must never be visible to another.
func TestParallelTestsGetIsolatedDatabases(t *testing.T) {
	t.Parallel()
	names := make(chan string, 2)

	for _, marker := range []string{"a", "b"} {
		t.Run(marker, func(t *testing.T) {
			t.Parallel()
			h := e2e.New(t)

			names <- h.DatabaseName()
			h.WriteIsolationMarker(marker)
			if got := h.IsolationMarkers(); len(got) != 1 || got[0] != marker {
				t.Fatalf("markers = %v, want only [%s]", got, marker)
			}
		})
	}
	t.Cleanup(func() {
		close(names)
		a, okA := <-names
		b, okB := <-names
		if !okA || !okB {
			return // a subtest failed before reporting; its own failure explains why
		}
		if a == b {
			t.Fatalf("both tests used database %q", a)
		}
	})
}
