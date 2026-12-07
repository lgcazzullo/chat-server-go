// Package http exposes the Amistad use cases over HTTP and translates domain
// errors into the stable error codes of the spec.
package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/luiscazzullo/chat-server/internal/friendship/app"
	"github.com/luiscazzullo/chat-server/internal/friendship/domain"
	"github.com/luiscazzullo/chat-server/internal/platform/httpx"
)

var errAlreadyFriends = &httpx.Error{Status: http.StatusConflict, Code: "already_friends", Message: "you are already friends"}

type handlers struct{ svc *app.Service }

// Register mounts the Amistad routes on r, every one behind requireBearer
// (httpx.RequireBearer).
func Register(r gin.IRouter, svc *app.Service, requireBearer gin.HandlerFunc) {
	h := handlers{svc: svc}
	authed := r.Group("", requireBearer)
	authed.POST("/friend-requests", h.sendRequest)
	authed.POST("/friend-requests/:id/accept", h.acceptRequest)
}

type profileJSON struct {
	ID       string `json:"id"`
	Username string `json:"username"`
}

func toProfileJSON(p app.PublicProfile) profileJSON {
	return profileJSON{ID: p.ID.String(), Username: p.Username}
}

type requestJSON struct {
	ID        string      `json:"id"`
	To        profileJSON `json:"to"`
	Status    string      `json:"status"`
	CreatedAt time.Time   `json:"created_at"`
}

func (h handlers) sendRequest(c *gin.Context) {
	// Only user_id is read: a Solicitud carries no text (spec story 8), and
	// any other field is ignored.
	var body struct {
		UserID string `json:"user_id"`
	}
	if !httpx.BindJSON(c, &body) {
		return
	}
	sent, err := h.svc.SendRequest(c.Request.Context(), httpx.PrincipalOf(c).UserID, body.UserID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, requestJSON{
		ID:        sent.ID.String(),
		To:        toProfileJSON(sent.To),
		Status:    string(domain.RequestPending), // what its sender always sees (Rechazo silencioso)
		CreatedAt: sent.CreatedAt,
	})
}

type friendshipJSON struct {
	User  profileJSON `json:"user"`
	Since time.Time   `json:"since"`
}

func (h handlers) acceptRequest(c *gin.Context) {
	formed, err := h.svc.AcceptRequest(c.Request.Context(), httpx.PrincipalOf(c).UserID, c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, friendshipJSON{
		User:  toProfileJSON(formed.User),
		Since: formed.CreatedAt,
	})
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidUserID), errors.Is(err, domain.ErrSelfRequest):
		httpx.WriteError(c, httpx.Validation(map[string]string{"user_id": err.Error()}))
	case errors.Is(err, domain.ErrUserNotFound), errors.Is(err, domain.ErrRequestNotFound):
		httpx.WriteError(c, httpx.ErrNotFound)
	case errors.Is(err, domain.ErrAlreadyFriends):
		httpx.WriteError(c, errAlreadyFriends)
	default:
		httpx.WriteError(c, err)
	}
}
