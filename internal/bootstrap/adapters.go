package bootstrap

import (
	"context"

	friendship "github.com/luiscazzullo/chat-server/internal/friendship/app"
	identity "github.com/luiscazzullo/chat-server/internal/identity/app"
	"github.com/luiscazzullo/chat-server/internal/shared"
)

// userDirectory satisfies friendship's UserDirectory from Identity, so
// friendship never imports identity (ADR-0001).
type userDirectory struct{ identity *identity.Service }

func (d userDirectory) IsVerifiedUser(ctx context.Context, id shared.UserID) (bool, error) {
	return d.identity.IsVerifiedUser(ctx, id)
}

func (d userDirectory) PublicProfiles(ctx context.Context, ids []shared.UserID) (map[shared.UserID]friendship.PublicProfile, error) {
	profiles, err := d.identity.PublicProfiles(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[shared.UserID]friendship.PublicProfile, len(profiles))
	for id, p := range profiles {
		out[id] = friendship.PublicProfile{ID: p.ID, Username: p.Username}
	}
	return out, nil
}
