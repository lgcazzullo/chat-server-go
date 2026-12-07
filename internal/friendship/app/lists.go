package app

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/luiscazzullo/chat-server/internal/friendship/domain"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// Page is one page of a list, newest first. Next is where the next page
// starts, or nil if this is the last.
type Page[T any] struct {
	Items []T
	Next  *domain.Cursor
}

// ReceivedRequest is a Solicitud as its recipient sees it, with who sent it.
type ReceivedRequest struct {
	domain.FriendRequest
	From PublicProfile
}

// The lists take the cursor as the client sent it: empty for the first
// page, and domain.ErrInvalidCursor if it is not one this server handed out.

// ListFriends lists my Amistades, each with the other Usuario.
func (s *Service) ListFriends(ctx context.Context, me shared.UserID, rawCursor string) (Page[FormedFriendship], error) {
	return listPage(ctx, s, rawCursor,
		func(after *domain.Cursor, limit int) ([]domain.Friendship, error) {
			return s.d.Repo.ListFriendships(ctx, me, after, limit)
		},
		func(f domain.Friendship) shared.UserID { return f.Pair.Other(me) },
		func(f domain.Friendship) domain.Cursor {
			return domain.Cursor{CreatedAt: f.CreatedAt, ID: uuid.UUID(f.Pair.Other(me))}
		},
		func(f domain.Friendship, other PublicProfile) FormedFriendship {
			return FormedFriendship{Friendship: f, User: other}
		})
}

// ListIncoming lists the Solicitudes sent to me that are pending for me: a
// rejected one is no longer listed (spec story 11).
func (s *Service) ListIncoming(ctx context.Context, me shared.UserID, rawCursor string) (Page[ReceivedRequest], error) {
	return listPage(ctx, s, rawCursor,
		func(after *domain.Cursor, limit int) ([]domain.FriendRequest, error) {
			return s.d.Repo.ListIncoming(ctx, me, after, limit)
		},
		func(r domain.FriendRequest) shared.UserID { return r.SenderID },
		requestCursor,
		func(r domain.FriendRequest, from PublicProfile) ReceivedRequest {
			return ReceivedRequest{FriendRequest: r, From: from}
		})
}

// ListOutgoing lists the open Solicitudes I sent. A rejected one is listed
// too: its sender keeps seeing it pending (Rechazo silencioso).
func (s *Service) ListOutgoing(ctx context.Context, me shared.UserID, rawCursor string) (Page[SentRequest], error) {
	return listPage(ctx, s, rawCursor,
		func(after *domain.Cursor, limit int) ([]domain.FriendRequest, error) {
			return s.d.Repo.ListOutgoing(ctx, me, after, limit)
		},
		func(r domain.FriendRequest) shared.UserID { return r.RecipientID },
		requestCursor,
		func(r domain.FriendRequest, to PublicProfile) SentRequest {
			return SentRequest{FriendRequest: r, To: to}
		})
}

func requestCursor(r domain.FriendRequest) domain.Cursor {
	return domain.Cursor{CreatedAt: r.CreatedAt, ID: uuid.UUID(r.ID)}
}

// listPage reads the page of a list that rawCursor names. list reads the
// stored items; other gives an item's other Usuario, and position where it
// sits in the list; view joins an item with that Usuario's profile. Profiles are read in one call
// for the whole page.
func listPage[T, V any](
	ctx context.Context,
	s *Service,
	rawCursor string,
	list func(after *domain.Cursor, limit int) ([]T, error),
	other func(T) shared.UserID,
	position func(T) domain.Cursor,
	view func(T, PublicProfile) V,
) (Page[V], error) {
	var after *domain.Cursor
	if rawCursor != "" {
		c, err := domain.ParseCursor(rawCursor)
		if err != nil {
			return Page[V]{}, err
		}
		after = &c
	}
	// One more than a page, to learn whether another page follows.
	items, err := list(after, s.d.PageSize+1)
	if err != nil {
		return Page[V]{}, err
	}
	more := len(items) > s.d.PageSize
	if more {
		items = items[:s.d.PageSize]
	}
	page := Page[V]{Items: make([]V, 0, len(items))}
	if len(items) == 0 {
		return page, nil
	}
	ids := make([]shared.UserID, len(items))
	for i, it := range items {
		ids[i] = other(it)
	}
	profiles, err := s.d.Users.PublicProfiles(ctx, ids)
	if err != nil {
		return Page[V]{}, err
	}
	for _, it := range items {
		id := other(it)
		p, ok := profiles[id]
		if !ok { // Usuarios are never deleted
			return Page[V]{}, fmt.Errorf("friendship: no profile for user %s", id)
		}
		page.Items = append(page.Items, view(it, p))
	}
	if more {
		next := position(items[len(items)-1])
		page.Next = &next
	}
	return page, nil
}
