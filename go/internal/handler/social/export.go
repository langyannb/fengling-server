package socialhandler

import (
	"context"

	"github.com/fengling/share-server/internal/store"
)

// PublicGroup and PublicMessage let the admin handlers reuse the exact same
// response shapes without duplicating field lists.
type PublicGroup = groupResp
type PublicMessage = messageResp

func BuildGroupViews(ctx context.Context, s store.SocialStore, base []store.Group, userID int64) ([]PublicGroup, error) {
	a := &api{social: s}
	return a.buildGroups(ctx, base, userID)
}

func PublicMessageView(m store.Message, quotes map[int64]store.Quote) PublicMessage {
	return toMessageResp(m, quotes)
}
