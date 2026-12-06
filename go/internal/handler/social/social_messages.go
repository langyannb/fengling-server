package socialhandler

import (
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) messages(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	gid := int64(c.Int("group_id", 0))
	g, err := a.social.GetGroup(ctx, gid)
	if err != nil {
		return internal(c, err)
	}
	if g == nil || g.IsActive != 1 {
		return httpapi.BadRequest("群组不存在或已停用")
	}
	limit := c.Int("limit", 30)
	if limit < 1 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}
	q := store.MessageQuery{
		GroupID:  gid,
		AfterID:  int64(c.Int("after_id", 0)),
		BeforeID: int64(c.Int("before_id", 0)),
		AroundID: int64(c.Int("around_id", 0)),
		Limit:    limit,
	}
	rows, err := a.social.ListMessages(ctx, q)
	if err != nil {
		return internal(c, err)
	}

	quoteIDs := []int64{}
	seenQuote := map[int64]bool{}
	for _, m := range rows {
		if m.QuoteID > 0 && !seenQuote[m.QuoteID] {
			seenQuote[m.QuoteID] = true
			quoteIDs = append(quoteIDs, m.QuoteID)
		}
	}
	quotes, err := a.social.QuoteMessages(ctx, quoteIDs)
	if err != nil {
		return internal(c, err)
	}
	list := make([]messageResp, 0, len(rows))
	for _, m := range rows {
		list = append(list, toMessageResp(m, quotes))
	}

	hasMore := len(rows) >= limit
	hasMoreBefore := false
	if len(rows) > 0 {
		n, err := a.social.CountMessagesBefore(ctx, gid, rows[0].ID)
		if err != nil {
			return internal(c, err)
		}
		hasMoreBefore = n > 0
	}
	unread, err := a.social.UnreadMap(ctx, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	u := unread[gid]
	c.OK(map[string]any{
		"list":            list,
		"has_more":        hasMore,
		"has_more_before": hasMoreBefore,
		"unread":          u.Count,
		"first_unread_id": u.FirstID,
		"my_id":           c.User.ID,
	})
	return nil
}
