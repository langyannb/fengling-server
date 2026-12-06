package socialhandler

import (
	"strings"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

func (a *api) send(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	if c.User.IsActive != 1 {
		return httpapi.NewError(403, "你已被封禁")
	}
	gid := int64(c.Int("group_id", 0))
	clientMsgID := strings.TrimSpace(c.String("client_msg_id", ""))
	if len(clientMsgID) > 64 {
		return httpapi.BadRequest("client_msg_id 过长")
	}
	if clientMsgID != "" {
		dup, err := a.social.FindClientMessage(ctx, c.User.ID, clientMsgID)
		if err != nil {
			return internal(c, err)
		}
		if dup != nil {
			c.OK(map[string]any{
				"id": dup.ID, "group_id": dup.GroupID, "at_all": dup.AtAll,
				"quote_id": dup.QuoteID, "created_at": dup.CreatedAt,
			})
			return nil
		}
	}

	g, err := a.social.GetGroup(ctx, gid)
	if err != nil {
		return internal(c, err)
	}
	if g == nil || g.IsActive != 1 {
		return httpapi.BadRequest("群组不存在或已停用")
	}
	isAdmin := c.User.IsAdmin()
	member := false
	if !isAdmin {
		member, err = a.social.IsMember(ctx, gid, c.User.ID)
		if err != nil {
			return internal(c, err)
		}
		if !member {
			return httpapi.NewError(403, "请先加入群聊再发言")
		}
	}
	if g.AllMuted == 1 && !isAdmin {
		return httpapi.NewError(403, "群主已开启全体禁言, 暂时不能发言")
	}
	if !isAdmin {
		mute, err := a.profile.UserMuteState(ctx, c.User.ID, gid)
		if err != nil {
			return internal(c, err)
		}
		if mute != nil {
			msg := "你已被禁言"
			if left := mute.LeftText(time.Now()); left != "" {
				msg += " (" + left + ")"
			}
			if why := strings.TrimSpace(mute.Reason); why != "" {
				msg += ", 原因: " + why
			}
			return httpapi.NewError(403, msg)
		}
	}

	content := strings.TrimSpace(c.String("content", ""))
	image := strings.TrimSpace(c.String("image", ""))
	if image != "" && !strings.HasPrefix(image, a.chatPrefix) {
		return httpapi.BadRequest("图片地址不合法")
	}
	imageW := max64(0, int64(c.Int("image_w", 0)))
	imageH := max64(0, int64(c.Int("image_h", 0)))
	video := strings.TrimSpace(c.String("video", ""))
	if video != "" && !strings.HasPrefix(video, a.chatPrefix) {
		return httpapi.BadRequest("视频地址不合法")
	}
	if video != "" {
		enabled, err := a.videoEnabled(ctx)
		if err != nil {
			return internal(c, err)
		}
		if !enabled {
			return httpapi.BadRequest("视频消息功能未开启")
		}
	}
	vw, vh, vd, vs, apiErr := videoMeta(c)
	if apiErr != nil {
		return apiErr
	}
	msgType := ""
	if video != "" {
		msgType = "video"
	}
	if content == "" && image == "" && video == "" {
		return httpapi.BadRequest("消息内容不能为空")
	}
	if len([]rune(content)) > 500 {
		return httpapi.BadRequest("消息不能超过 500 个字")
	}
	notifyText := truncateRunes(content, 80)
	if content == "" {
		if video != "" {
			notifyText = "[视频]"
		} else {
			notifyText = "[图片]"
		}
	}
	brief := truncateRunes(content, 60)
	if content == "" {
		if video != "" {
			brief = "[视频]"
		} else {
			brief = "[图片]"
		}
	}

	lastAt, found, err := a.social.LastUserMessageAt(ctx, c.User.ID, gid)
	if err != nil {
		return internal(c, err)
	}
	if found {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", lastAt, time.Local); err == nil &&
			t.After(time.Now().Add(-2*time.Second)) {
			return httpapi.BadRequest("发送太快了, 请稍后再试")
		}
	}

	atRaw, _ := c.Params.Get("at")
	at := parseAtParam(atRaw, c.User.ID)
	atAll := isAdmin && (c.Int("at_all", 0) == 1 || strings.Contains(content, "@所有人"))
	atStore := at
	if atAll {
		atStore = append([]int64{0}, at...)
	}
	quoteID := int64(c.Int("quote_id", 0))
	if quoteID > 0 {
		ok, err := a.social.QuoteExists(ctx, quoteID, gid)
		if err != nil {
			return internal(c, err)
		}
		if !ok {
			quoteID = 0
		}
	}
	mid, err := a.social.InsertGroupMessage(ctx, store.NewMessage{
		GroupID: gid, UserID: c.User.ID, Content: content, Image: image, ImageW: imageW, ImageH: imageH,
		Video: video, VideoW: vw, VideoH: vh, VideoDuration: vd, VideoSize: vs,
		AtUsers: int64sCSV(atStore), QuoteID: quoteID, MsgType: msgType,
	})
	if err != nil {
		return internal(c, err)
	}
	now := time.Now().Format("2006-01-02 15:04:05")

	if clientMsgID != "" {
		if err := a.social.SaveClientMessage(ctx, c.User.ID, clientMsgID,
			store.SentMessage{ID: mid, GroupID: gid, CreatedAt: now, AtAll: boolInt(atAll), QuoteID: quoteID}); err != nil {
			c.Log.Warn("save client_msg_id", "request_id", c.RequestID, "user_id", c.User.ID, "error", err)
		}
	}

	memberIDs, err := a.social.GroupMemberIDs(ctx, gid, c.User.ID)
	if err != nil {
		return internal(c, err)
	}
	link := "msg:" + int64sCSV([]int64{gid}) + ":" + int64sCSV([]int64{mid})
	if atAll {
		for _, uid := range memberIDs {
			if err := a.store.PushNotification(ctx, uid, "「"+g.Name+"」有人 @了所有人", notifyText, "social"); err != nil {
				c.Log.Warn("mention-all notification", "request_id", c.RequestID, "user_id", uid, "error", err)
			}
		}
	} else {
		if len(at) > 0 {
			memberSet := map[int64]bool{}
			for _, uid := range memberIDs {
				memberSet[uid] = true
			}
			for _, uid := range at {
				if !memberSet[uid] {
					continue
				}
				if err := a.social.PushNotificationLink(ctx, uid,
					"有人在「"+g.Name+"」@了你", notifyText, "social", link); err != nil {
					c.Log.Warn("mention notification", "request_id", c.RequestID, "user_id", uid, "error", err)
				}
			}
		}
		atSet := map[int64]bool{}
		for _, uid := range at {
			atSet[uid] = true
		}
		muted, err := a.social.MutedUserIDs(ctx, gid)
		if err != nil {
			return internal(c, err)
		}
		senderName := displayName(c.User.ID, c.User.Nickname, c.User.Username)
		for _, uid := range memberIDs {
			if atSet[uid] || muted[uid] {
				continue
			}
			if err := a.social.MergeNotification(ctx, uid,
				"「"+g.Name+"」新消息", senderName+": "+brief, "social", link); err != nil {
				c.Log.Warn("group notification", "request_id", c.RequestID, "user_id", uid, "error", err)
			}
		}
	}

	a.notifier.Group(ctx, mid)

	c.OK(map[string]any{
		"id": mid, "group_id": gid, "at_all": boolInt(atAll),
		"quote_id": quoteID, "created_at": now,
	})
	return nil
}

func videoMeta(c *httpapi.Ctx) (w, h, d, s int64, apiErr *httpapi.APIError) {
	w = int64(c.Int("video_w", 0))
	h = int64(c.Int("video_h", 0))
	d = int64(c.Int("video_duration", 0))
	s = int64(c.Int("video_size", 0))
	if w < 0 || w > 10000 || h < 0 || h > 10000 {
		return 0, 0, 0, 0, httpapi.BadRequest("视频尺寸参数不合法")
	}
	if d < 0 || d > 3600 {
		return 0, 0, 0, 0, httpapi.BadRequest("视频时长参数不合法 (最长 60 分钟)")
	}
	if s < 0 || s > 2147483647 {
		return 0, 0, 0, 0, httpapi.BadRequest("视频大小参数不合法")
	}
	return w, h, d, s, nil
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
