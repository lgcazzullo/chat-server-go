// Package http exposes the Identity use cases over HTTP and translates domain
// errors into the stable error codes of the spec.
package http

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/luiscazzullo/chat-server/internal/identity/app"
	"github.com/luiscazzullo/chat-server/internal/identity/domain"
	"github.com/luiscazzullo/chat-server/internal/platform/httpx"
)

var (
	errUsernameTaken    = &httpx.Error{Status: http.StatusConflict, Code: "username_taken", Message: "username is already taken"}
	errUsernameReserved = &httpx.Error{Status: http.StatusBadRequest, Code: "username_reserved", Message: "username is reserved"}
	errInvalidToken     = &httpx.Error{Status: http.StatusBadRequest, Code: "invalid_token", Message: "token is invalid, expired or already used"}
)

// accepted is the body of every 202, identical whether or not an email
// exists, so responses cannot be used to enumerate them (ADR-0005).
var accepted = gin.H{"status": "accepted"}

type handlers struct{ svc *app.Service }

// Register mounts the Identity routes on r.
func Register(r gin.IRouter, svc *app.Service) {
	h := handlers{svc: svc}
	auth := r.Group("/auth")
	auth.POST("/register", h.register)
	auth.POST("/verify-email", h.verifyEmail)
	auth.POST("/resend-verification", h.resendVerification)
}

func (h handlers) register(c *gin.Context) {
	var body struct {
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !bind(c, &body) {
		return
	}
	err := h.svc.Register(c.Request.Context(), app.RegisterInput{Email: body.Email, Username: body.Username, Password: body.Password})
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, accepted)
}

func (h handlers) verifyEmail(c *gin.Context) {
	var body struct {
		Token string `json:"token"`
	}
	if !bind(c, &body) {
		return
	}
	if err := h.svc.VerifyEmail(c.Request.Context(), body.Token); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h handlers) resendVerification(c *gin.Context) {
	var body struct {
		Email string `json:"email"`
	}
	if !bind(c, &body) {
		return
	}
	if err := h.svc.ResendVerification(c.Request.Context(), body.Email); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, accepted)
}

// bind decodes the JSON body into dst, answering validation_error if it is malformed.
func bind(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		httpx.WriteError(c, httpx.Validation(map[string]string{"body": "must be a JSON object"}))
		return false
	}
	return true
}

func writeError(c *gin.Context, err error) {
	var fe domain.FieldErrors
	switch {
	case errors.As(err, &fe):
		httpx.WriteError(c, httpx.Validation(fe))
	case errors.Is(err, domain.ErrUsernameTaken):
		httpx.WriteError(c, errUsernameTaken)
	case errors.Is(err, domain.ErrUsernameReserved):
		httpx.WriteError(c, errUsernameReserved)
	case errors.Is(err, domain.ErrInvalidToken):
		httpx.WriteError(c, errInvalidToken)
	default:
		httpx.WriteError(c, err)
	}
}
