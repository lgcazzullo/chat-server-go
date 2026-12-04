package e2e_test

import (
	"net/http"
	"testing"

	"github.com/luiscazzullo/chat-server/test/e2e"
)

func TestHealthzReportsOKWhenDatabaseIsReachable(t *testing.T) {
	t.Parallel()
	h := e2e.New(t)

	res := h.Get("/healthz")

	res.ExpectStatus(http.StatusOK)
	res.ExpectJSONField("status", "ok")
}

func TestHealthzReportsUnavailableWhenDatabaseIsUnreachable(t *testing.T) {
	t.Parallel()
	h := e2e.New(t)
	h.BreakDatabase()

	res := h.Get("/healthz")

	res.ExpectStatus(http.StatusServiceUnavailable)
	res.ExpectErrorCode("database_unavailable")
}
