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
	authed.POST("/friend-requests/:id/reject", h.rejectRequest)
	authed.DELETE("/friend-requests/:id", h.cancelRequest)
	authed.GET("/friends", h.listFriends)
	authed.DELETE("/friends/:user_id", h.unfriend)
	authed.GET("/friend-requests/incoming", h.listIncoming)
	authed.GET("/friend-requests/outgoing", h.listOutgoing)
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
	switch sent.Outcome {
	case app.SendCreated:
		c.JSON(http.StatusCreated, toSentRequestJSON(sent.Request))
	case app.SendResent:
		c.JSON(http.StatusOK, toSentRequestJSON(sent.Request))
	case app.SendCrossed:
		c.JSON(http.StatusOK, toFriendshipJSON(sent.Friendship))
	}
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
	c.JSON(http.StatusOK, toFriendshipJSON(formed))
}

func toFriendshipJSON(f app.FormedFriendship) friendshipJSON {
	return friendshipJSON{User: toProfileJSON(f.User), Since: f.CreatedAt}
}

func (h handlers) rejectRequest(c *gin.Context) {
	if err := h.svc.RejectRequest(c.Request.Context(), httpx.PrincipalOf(c).UserID, c.Param("id")); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h handlers) cancelRequest(c *gin.Context) {
	if err := h.svc.CancelRequest(c.Request.Context(), httpx.PrincipalOf(c).UserID, c.Param("id")); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h handlers) unfriend(c *gin.Context) {
	if err := h.svc.Unfriend(c.Request.Context(), httpx.PrincipalOf(c).UserID, c.Param("user_id")); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// pageJSON is a page of a list. NextCursor is null on the last page.
type pageJSON[T any] struct {
	Items      []T     `json:"items"`
	NextCursor *string `json:"next_cursor"`
}

// writePage answers 200 with page, each item rendered by render, or with
// the error err if there is one.
func writePage[T, J any](c *gin.Context, page app.Page[T], err error, render func(T) J) {
	if err != nil {
		writeError(c, err)
		return
	}
	out := pageJSON[J]{Items: make([]J, len(page.Items))}
	for i, it := range page.Items {
		out.Items[i] = render(it)
	}
	if page.Next != nil {
		next := page.Next.String()
		out.NextCursor = &next
	}
	c.JSON(http.StatusOK, out)
}

func (h handlers) listFriends(c *gin.Context) {
	page, err := h.svc.ListFriends(c.Request.Context(), httpx.PrincipalOf(c).UserID, c.Query("cursor"))
	writePage(c, page, err, toFriendshipJSON)
}

type receivedRequestJSON struct {
	ID        string      `json:"id"`
	From      profileJSON `json:"from"`
	CreatedAt time.Time   `json:"created_at"`
}

func (h handlers) listIncoming(c *gin.Context) {
	page, err := h.svc.ListIncoming(c.Request.Context(), httpx.PrincipalOf(c).UserID, c.Query("cursor"))
	writePage(c, page, err, func(r app.ReceivedRequest) receivedRequestJSON {
		return receivedRequestJSON{ID: r.ID.String(), From: toProfileJSON(r.From), CreatedAt: r.CreatedAt}
	})
}

func (h handlers) listOutgoing(c *gin.Context) {
	page, err := h.svc.ListOutgoing(c.Request.Context(), httpx.PrincipalOf(c).UserID, c.Query("cursor"))
	writePage(c, page, err, toSentRequestJSON)
}

// toSentRequestJSON is a Solicitud as its sender sees it: always pending,
// even if its recipient rejected it (Rechazo silencioso).
func toSentRequestJSON(r app.SentRequest) requestJSON {
	return requestJSON{
		ID:        r.ID.String(),
		To:        toProfileJSON(r.To),
		Status:    string(domain.RequestPending),
		CreatedAt: r.CreatedAt,
	}
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidUserID), errors.Is(err, domain.ErrSelfRequest):
		httpx.WriteError(c, httpx.Validation(map[string]string{"user_id": err.Error()}))
	case errors.Is(err, domain.ErrInvalidCursor):
		httpx.WriteError(c, httpx.Validation(map[string]string{"cursor": err.Error()}))
	case errors.Is(err, domain.ErrUserNotFound), errors.Is(err, domain.ErrRequestNotFound),
		errors.Is(err, domain.ErrFriendNotFound):
		httpx.WriteError(c, httpx.ErrNotFound)
	case errors.Is(err, domain.ErrAlreadyFriends):
		httpx.WriteError(c, errAlreadyFriends)
	default:
		httpx.WriteError(c, err)
	}
}
