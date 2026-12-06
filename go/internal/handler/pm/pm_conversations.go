package pmhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) conversations(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	meID := c.User.ID
	rows, err := a.pm.ListConversations(ctx, meID)
	if err != nil {
		return internal(c, err)
	}
	lastIDs := []int64{}
	for _, conv := range rows {
		if conv.LastMessageID > 0 {
			lastIDs = append(lastIDs, conv.LastMessageID)
		}
	}
	lasts, err := a.pm.PMessagesByIDs(ctx, lastIDs)
	if err != nil {
		return internal(c, err)
	}
	unread, err := a.pm.PMUnreadMap(ctx, meID)
	if err != nil {
		return internal(c, err)
	}
	list := make([]conversationResp, 0, len(rows))
	for _, conv := range rows {
		item := conversationResp{
			ConvID: conv.ID, User: toUserBrief(conv.Other), LastTime: conv.LastAt,
		}
		if msg, ok := lasts[conv.LastMessageID]; ok {
			m := toPMResp(msg, meID)
			item.Last = &m
		}
		if u, ok := unread[conv.ID]; ok {
			item.Unread, item.FirstUnreadID = int64(u.Count), u.FirstID
		}
		list = append(list, item)
	}
	totalUnread := int64(0)
	for _, u := range unread {
		totalUnread += int64(u.Count)
	}
	c.OK(map[string]any{"list": list, "total_unread": totalUnread})
	return nil
}
