package socialhandler

import (
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) noticeSet(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	gid := int64(c.Int("group_id", 0))
	g, err := a.social.GetGroup(ctx, gid)
	if err != nil {
		return internal(c, err)
	}
	// Admin notice editing also works for disabled groups (PHP allowInactive=true).
	if g == nil {
		return httpapi.BadRequest("群组不存在或已停用")
	}
	notice := strings.TrimSpace(c.String("notice", ""))
	if len([]rune(notice)) > 500 {
		return httpapi.BadRequest("公告不能超过 500 个字")
	}
	if err := a.social.SetGroupNotice(ctx, gid, notice); err != nil {
		return internal(c, err)
	}
	if notice != "" {
		members, err := a.social.GroupMemberIDs(ctx, gid, c.User.ID)
		if err != nil {
			return internal(c, err)
		}
		for _, uid := range members {
			if err := a.social.MergeNotification(ctx, uid,
				"「"+g.Name+"」群公告更新", truncateRunes(notice, 80), "social", "notice:"+int64sCSV([]int64{gid})); err != nil {
				c.Log.Warn("notice notification", "request_id", c.RequestID, "user_id", uid, "error", err)
			}
		}
	}
	c.OK(map[string]any{"ok": true, "notified": notice != ""})
	return nil
}
