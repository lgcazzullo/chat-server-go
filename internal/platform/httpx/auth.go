package httpx

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/luiscazzullo/chat-server/internal/shared"
)

// ErrUnauthorized answers a request without a valid Bearer access token.
var ErrUnauthorized = &Error{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "a valid bearer access token is required"}

// Principal is who an access token speaks for: a Usuario through one Sesión.
type Principal struct {
	UserID    shared.UserID
	SessionID shared.SessionID
}

// AccessTokenVerifier checks an access token (ADR-0004): its signature and
// that it has not expired at now.
type AccessTokenVerifier interface {
	Verify(token string, now time.Time) (shared.UserID, shared.SessionID, error)
}

const principalKey = "httpx.principal"

// RequireBearer authenticates the request's access token without going to
// the database (ADR-0004) and makes its Principal available to later
// handlers through PrincipalOf. Any missing or invalid token is answered
// with ErrUnauthorized. Every feature mounts its authenticated routes behind
// it, so none of them depends on Identity to know who is calling.
func RequireBearer(tokens AccessTokenVerifier, clock shared.Clock) gin.HandlerFunc {
	return func(c *gin.Context) {
		scheme, token, ok := strings.Cut(c.GetHeader("Authorization"), " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
			WriteError(c, ErrUnauthorized)
			return
		}
		userID, sessionID, err := tokens.Verify(token, clock.Now())
		if err != nil {
			WriteError(c, ErrUnauthorized)
			return
		}
		c.Set(principalKey, Principal{UserID: userID, SessionID: sessionID})
		c.Next()
	}
}

// PrincipalOf is who the request acts for. Only valid behind RequireBearer.
func PrincipalOf(c *gin.Context) Principal {
	return c.MustGet(principalKey).(Principal)
}
