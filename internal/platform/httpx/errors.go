// Package httpx holds the HTTP conventions shared by every feature's adapters:
// the error envelope and the single place where errors become responses.
// Feature adapters translate their domain errors into *Error values; anything
// else is reported as an internal error.
package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Error is a failure with a stable, snake_case code that clients and tests
// match on. Message is for humans and may change freely.
type Error struct {
	Status  int
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

var (
	ErrNotFound            = &Error{Status: http.StatusNotFound, Code: "not_found", Message: "resource not found"}
	ErrDatabaseUnavailable = &Error{Status: http.StatusServiceUnavailable, Code: "database_unavailable", Message: "database is not reachable"}
	errInternal            = &Error{Status: http.StatusInternalServerError, Code: "internal", Message: "internal error"}
)

type envelope struct {
	Error envelopeBody `json:"error"`
}

type envelopeBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// WriteError renders err in the standard envelope. Errors that are not *Error
// are treated as internal and never leak their text to the client.
func WriteError(c *gin.Context, err error) {
	var e *Error
	if !errors.As(err, &e) {
		slog.ErrorContext(c.Request.Context(), "internal error", "method", c.Request.Method, "path", c.Request.URL.Path, "err", err)
		e = errInternal
	}
	c.AbortWithStatusJSON(e.Status, envelope{Error: envelopeBody{Code: e.Code, Message: e.Message}})
}
