// Package http exposes the Identity use cases over HTTP and translates domain
// errors into the stable error codes of the spec.
package http

import (
	"errors"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/luiscazzullo/chat-server/internal/identity/app"
	"github.com/luiscazzullo/chat-server/internal/identity/domain"
	"github.com/luiscazzullo/chat-server/internal/platform/httpx"
)

var (
	errUsernameTaken    = &httpx.Error{Status: http.StatusConflict, Code: "username_taken", Message: "username is already taken"}
	errUsernameReserved = &httpx.Error{Status: http.StatusBadRequest, Code: "username_reserved", Message: "username is reserved"}
	errInvalidToken     = &httpx.Error{Status: http.StatusBadRequest, Code: "invalid_token", Message: "token is invalid, expired or already used"}
	// One error for an unknown email, a wrong password and an unverified
	// email, so a login cannot be used to enumerate emails (ADR-0005).
	errInvalidCredentials  = &httpx.Error{Status: http.StatusUnauthorized, Code: "invalid_credentials", Message: "email or password is incorrect"}
	errInvalidRefreshToken = &httpx.Error{Status: http.StatusUnauthorized, Code: "invalid_refresh_token", Message: "refresh token is invalid, expired, already used or revoked"}
	errUnauthorized        = &httpx.Error{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "a valid bearer access token is required"}
	errRateLimited         = &httpx.Error{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: "too many attempts, retry later"}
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
	auth.POST("/login", h.login)
	auth.POST("/refresh", h.refresh)
	auth.POST("/forgot-password", h.forgotPassword)
	auth.POST("/reset-password", h.resetPassword)

	authed := r.Group("", h.requireBearer)
	authed.GET("/me", h.me)
	authed.GET("/users/:username", h.lookup)
	authed.POST("/auth/logout", h.logout)
	authed.POST("/auth/logout-all", h.logoutAll)
	authed.POST("/auth/change-password", h.changePassword)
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
	err := h.svc.Register(c.Request.Context(), app.RegisterInput{ClientIP: clientIP(c), Email: body.Email, Username: body.Username, Password: body.Password})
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
	if err := h.svc.ResendVerification(c.Request.Context(), clientIP(c), body.Email); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, accepted)
}

func (h handlers) forgotPassword(c *gin.Context) {
	var body struct {
		Email string `json:"email"`
	}
	if !bind(c, &body) {
		return
	}
	if err := h.svc.ForgotPassword(c.Request.Context(), clientIP(c), body.Email); err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, accepted)
}

func (h handlers) resetPassword(c *gin.Context) {
	var body struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if !bind(c, &body) {
		return
	}
	if err := h.svc.ResetPassword(c.Request.Context(), clientIP(c), body.Token, body.NewPassword); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h handlers) login(c *gin.Context) {
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !bind(c, &body) {
		return
	}
	t, err := h.svc.Login(c.Request.Context(), clientIP(c), body.Email, body.Password)
	if err != nil {
		writeError(c, err)
		return
	}
	writeTokens(c, t)
}

func (h handlers) refresh(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	if !bind(c, &body) {
		return
	}
	t, err := h.svc.Refresh(c.Request.Context(), body.RefreshToken)
	if err != nil {
		writeError(c, err)
		return
	}
	writeTokens(c, t)
}

// writeTokens answers login and refresh, which share one response shape.
func writeTokens(c *gin.Context, t app.Tokens) {
	c.JSON(http.StatusOK, gin.H{
		"access_token":  t.AccessToken,
		"refresh_token": t.RefreshToken,
		"token_type":    "Bearer",
		"expires_in":    int(t.ExpiresIn.Seconds()),
		"session_id":    t.SessionID.String(),
	})
}

func (h handlers) me(c *gin.Context) {
	u, err := h.svc.GetMe(c.Request.Context(), principal(c))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": u.ID.String(), "username": u.Username.String(), "email": u.Email.String()})
}

func (h handlers) lookup(c *gin.Context) {
	p, err := h.svc.LookupByUsername(c.Request.Context(), c.Param("username"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"id": p.ID.String(), "username": p.Username})
}

func (h handlers) logout(c *gin.Context) {
	if err := h.svc.Logout(c.Request.Context(), principal(c)); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h handlers) logoutAll(c *gin.Context) {
	if err := h.svc.LogoutAll(c.Request.Context(), principal(c)); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h handlers) changePassword(c *gin.Context) {
	var body struct {
		CurrentPassword string `json:"current_password"`
		NewPassword     string `json:"new_password"`
	}
	if !bind(c, &body) {
		return
	}
	if err := h.svc.ChangePassword(c.Request.Context(), principal(c), body.CurrentPassword, body.NewPassword); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

const principalKey = "identity.principal"

// requireBearer authenticates the request's access token and makes its
// Usuario and Sesión available to later handlers through principal.
func (h handlers) requireBearer(c *gin.Context) {
	scheme, token, ok := strings.Cut(c.GetHeader("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
		httpx.WriteError(c, errUnauthorized)
		return
	}
	p, err := h.svc.Authenticate(token)
	if err != nil {
		writeError(c, err)
		return
	}
	c.Set(principalKey, p)
	c.Next()
}

// principal is who the request acts for. Only valid behind requireBearer.
func principal(c *gin.Context) app.Principal {
	return c.MustGet(principalKey).(app.Principal)
}

// bind decodes the JSON body into dst, answering payload_too_large if it
// exceeds the body limit and validation_error if it is malformed.
func bind(c *gin.Context, dst any) bool {
	err := c.ShouldBindJSON(dst)
	var tooLarge *http.MaxBytesError
	switch {
	case err == nil:
		return true
	case errors.As(err, &tooLarge):
		httpx.WriteError(c, httpx.ErrPayloadTooLarge)
	default:
		httpx.WriteError(c, httpx.Validation(map[string]string{"body": "must be a JSON object"}))
	}
	return false
}

func writeError(c *gin.Context, err error) {
	var fe domain.FieldErrors
	var limited *app.RateLimitedError
	switch {
	case errors.As(err, &fe):
		httpx.WriteError(c, httpx.Validation(fe))
	case errors.As(err, &limited):
		c.Header("Retry-After", retryAfterSeconds(limited.RetryAfter))
		httpx.WriteError(c, errRateLimited)
	case errors.Is(err, domain.ErrUsernameTaken):
		httpx.WriteError(c, errUsernameTaken)
	case errors.Is(err, domain.ErrUsernameReserved):
		httpx.WriteError(c, errUsernameReserved)
	case errors.Is(err, domain.ErrInvalidToken):
		httpx.WriteError(c, errInvalidToken)
	case errors.Is(err, domain.ErrInvalidCredentials):
		httpx.WriteError(c, errInvalidCredentials)
	case errors.Is(err, domain.ErrInvalidRefreshToken):
		httpx.WriteError(c, errInvalidRefreshToken)
	case errors.Is(err, domain.ErrUserNotFound):
		httpx.WriteError(c, httpx.ErrNotFound)
	case errors.Is(err, domain.ErrUnauthenticated):
		httpx.WriteError(c, errUnauthorized)
	default:
		httpx.WriteError(c, err)
	}
}

// retryAfterSeconds renders d as Retry-After's whole seconds, rounded up so
// a client that waits that long finds quota, and at least 1.
func retryAfterSeconds(d time.Duration) string {
	secs := int((d + time.Second - 1) / time.Second)
	return strconv.Itoa(max(secs, 1))
}

// clientIP is who a request counts against for rate limiting: the client's
// address, or for IPv6 its /64, since a client usually holds a whole /64 and
// can switch addresses within it at will.
func clientIP(c *gin.Context) string {
	raw := c.ClientIP()
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return raw
	}
	addr = addr.Unmap().WithZone("")
	if addr.Is4() {
		return addr.String()
	}
	return netip.PrefixFrom(addr, 64).Masked().String()
}
