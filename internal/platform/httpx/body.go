package httpx

import (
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
