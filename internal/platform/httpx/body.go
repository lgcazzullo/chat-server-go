package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// MaxBodyBytes caps every request body. The largest legitimate body (a
// register) is well under 1 KiB; the cap keeps a huge payload from being
// read, or hashed as a password, at all.
const MaxBodyBytes = 64 * 1024

// LimitBody makes reading past limit bytes of the body fail with
// *http.MaxBytesError, which handlers report as ErrPayloadTooLarge.
func LimitBody(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		c.Next()
	}
}

// BindJSON decodes the JSON body into dst, answering ErrPayloadTooLarge if it
// exceeds the body limit and a validation_error if it is malformed. It
// reports whether the handler may go on.
func BindJSON(c *gin.Context, dst any) bool {
	err := c.ShouldBindJSON(dst)
	var tooLarge *http.MaxBytesError
	switch {
	case err == nil:
		return true
	case errors.As(err, &tooLarge):
		WriteError(c, ErrPayloadTooLarge)
	default:
		WriteError(c, Validation(map[string]string{"body": "must be a JSON object"}))
	}
	return false
}
