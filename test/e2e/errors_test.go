package e2e_test

import (
	"net/http"
	"testing"

	"github.com/luiscazzullo/chat-server/test/e2e"
)

func TestUnknownRouteReturnsNotFoundInStandardErrorEnvelope(t *testing.T) {
	t.Parallel()
	h := e2e.New(t)

	res := h.Get("/does-not-exist")

	res.ExpectStatus(http.StatusNotFound)
	res.ExpectErrorCode("not_found")
}
