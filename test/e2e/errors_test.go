package e2e_test

import (
	"net/http"
	"strings"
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

// Bodies are capped so a huge payload (e.g. a megabyte "password") cannot tie
// up the server before any handler logic runs.
func TestOversizedBodyIsRejected(t *testing.T) {
	t.Parallel()
	h := e2e.New(t)
	password := strings.Repeat("x", 70*1024)

	res := h.PostRaw("/auth/login", []byte(`{"email":"ana@example.com","password":"`+password+`"}`))

	res.ExpectStatus(http.StatusRequestEntityTooLarge)
	res.ExpectErrorCode("payload_too_large")
}

func TestBodyJustUnderTheLimitIsAccepted(t *testing.T) {
	t.Parallel()
	h := e2e.New(t)
	padding := strings.Repeat(" ", 60*1024) // JSON whitespace

	res := h.PostRaw("/auth/login", []byte(`{"email":"ana@example.com","password":"correct horse"}`+padding))

	res.ExpectStatus(http.StatusUnauthorized)
	res.ExpectErrorCode("invalid_credentials")
}
