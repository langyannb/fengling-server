package pmhandler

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
	meID := c.User.ID
	clientMsgID := strings.TrimSpace(c.String("client_msg_id", ""))
	if len(clientMsgID) > 64 {
		return httpapi.BadRequest("client_msg_id 过长")
	}
	if clientMsgID != "" {
		dup, err := a.pm.FindPMClientMessage(ctx, meID, clientMsgID)
		if err != nil {
			return internal(c, err)
		}
		if dup != nil {
			c.OK(map[string]any{"id": dup.ID, "conv_id": dup.ConvID, "created_at": dup.CreatedAt})
			return nil
		}
	}

	toID := int64(c.Int("to_user", 0))
	cid := int64(c.Int("conv_id", 0))
	if toID <= 0 && cid > 0 {
		conv, err := a.pm.GetConversation(ctx, cid)
		if err != nil {
			return internal(c, err)
		}
		if conv == nil || (conv.UserA != meID && conv.UserB != meID) {
			return httpapi.BadRequest("会话不存在")
		}
		if conv.UserA == meID {
			toID = conv.UserB
		} else {
			toID = conv.UserA
		}
	}
	if toID <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if toID == meID {
		return httpapi.BadRequest("不能给自己发私聊")
	}
	if !c.User.IsAdmin() {
		mute, err := a.profile.UserMuteState(ctx, meID, 0)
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
	target, err := a.store.FindUserByID(ctx, toID)
	if err != nil && !isNotFound(err) {
		return internal(c, err)
	}
	if target == nil || target.IsActive != 1 {
		return httpapi.BadRequest("对方不存在或已被封禁")
	}

	content := strings.TrimSpace(c.String("content", ""))
	image := strings.TrimSpace(c.String("image", ""))
	if image != "" && !strings.HasPrefix(image, s3ChatPrefix) {
		return httpapi.BadRequest("图片地址不合法")
	}
	imageW := max64(0, int64(c.Int("image_w", 0)))
	imageH := max64(0, int64(c.Int("image_h", 0)))
	video := strings.TrimSpace(c.String("video", ""))
	if video != "" && !strings.HasPrefix(video, s3ChatPrefix) {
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

	cid, err = a.pm.EnsureConversation(ctx, meID, toID)
	if err != nil {
		return internal(c, err)
	}
	if cid <= 0 {
		return httpapi.BadRequest("会话创建失败, 请稍后重试")
	}
	lastAt, found, err := a.pm.LastUserPMMessageAt(ctx, meID)
	if err != nil {
		return internal(c, err)
	}
	if found {
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", lastAt, time.Local); err == nil &&
			t.After(time.Now().Add(-2*time.Second)) {
			return httpapi.BadRequest("发送太快了, 请稍后再试")
		}
	}

	mid, err := a.pm.InsertPMMessage(ctx, store.NewPMMessage{
		ConvID: cid, FromUser: meID, ToUser: toID, Content: content, Image: image,
		ImageW: imageW, ImageH: imageH, Video: video, VideoW: vw, VideoH: vh,
		VideoDuration: vd, VideoSize: vs, MsgType: msgType,
	})
	if err != nil {
		return internal(c, err)
	}
	if err := a.pm.UpdateConversationLast(ctx, cid, mid); err != nil {
		return internal(c, err)
	}
	now := time.Now().Format("2006-01-02 15:04:05")
	if clientMsgID != "" {
		if err := a.pm.SavePMClientMessage(ctx, meID, clientMsgID,
			store.SentPM{ID: mid, ConvID: cid, CreatedAt: now}); err != nil {
			c.Log.Warn("save pm client_msg_id", "request_id", c.RequestID, "user_id", meID, "error", err)
		}
	}

	myName := briefName(c.User.Nickname, c.User.Username)
	brief := truncateRunes(content, 60)
	if content == "" {
		if video != "" {
			brief = "[视频]"
		} else {
			brief = "[图片]"
		}
	}
	if err := a.pm.MergeNotification(ctx, toID, myName+" 给你发来私聊", brief, "pm",
		"pm:"+int64String(cid)+":"+int64String(mid)); err != nil {
		c.Log.Warn("pm notification", "request_id", c.RequestID, "user_id", toID, "error", err)
	}
	a.notifier.PM(ctx, mid)

	c.OK(map[string]any{"id": mid, "conv_id": cid, "created_at": now})
	return nil
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
