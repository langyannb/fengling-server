package pmhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) messages(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	meID := c.User.ID
	cid := int64(c.Int("conv_id", 0))
	otherID := int64(c.Int("user_id", 0))
	if cid <= 0 && otherID > 0 {
		id, err := a.profile.FindConversationID(ctx, meID, otherID)
		if err != nil {
			return internal(c, err)
		}
		cid = id
	}
	if cid <= 0 {
		c.OK(map[string]any{
			"conv_id": 0, "other": nil, "list": []pmMessageResp{},
			"has_more_before": 0, "unread": 0, "first_unread_id": 0, "my_id": meID,
		})
		return nil
	}
	conv, err := a.pm.GetConversation(ctx, cid)
	if err != nil {
		return internal(c, err)
	}
	if conv == nil || (conv.UserA != meID && conv.UserB != meID) {
		return httpapi.BadRequest("会话不存在")
	}
	otherID = conv.UserA
	if conv.UserA == meID {
		otherID = conv.UserB
	}
	other := otherResp{ID: otherID, Role: "user"}
	if u, err := a.store.FindUserByID(ctx, otherID); err == nil {
		other = otherResp{
			ID: u.ID, Username: u.Username,
			Nickname: briefName(u.Nickname, u.Username),
			Avatar:   u.Avatar, Bio: u.Bio, Role: u.Role, CreatedAt: u.CreatedAt,
			Tags: userTags(u.Tags),
		}
	} else if err != nil && !isNotFound(err) {
		return internal(c, err)
	}

	limit := c.Int("limit", 30)
	if limit < 1 {
		limit = 1
	}
	if limit > 50 {
		limit = 50
	}
	rows, err := a.pm.ListPMMessages(ctx, pmQuery(c, cid, limit))
	if err != nil {
		return internal(c, err)
	}
	list := make([]pmMessageResp, 0, len(rows))
	for _, m := range rows {
		list = append(list, toPMResp(m, meID))
	}
	hasMoreBefore := 0
	if len(rows) > 0 {
		n, err := a.pm.CountPMMessagesBefore(ctx, cid, rows[0].ID)
		if err != nil {
			return internal(c, err)
		}
		if n > 0 {
			hasMoreBefore = 1
		}
	}
	unread, err := a.pm.PMUnreadMap(ctx, meID)
	if err != nil {
		return internal(c, err)
	}
	u := unread[cid]
	c.OK(map[string]any{
		"conv_id": cid, "other": other, "list": list,
		"has_more_before": hasMoreBefore, "unread": u.Count,
		"first_unread_id": u.FirstID, "my_id": meID,
	})
	return nil
}
