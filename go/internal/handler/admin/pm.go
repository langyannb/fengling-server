package adminhandler

import (
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
)

type adminConversationResp struct {
	ID           int64         `json:"id"`
	UserA        userBriefResp `json:"user_a"`
	UserB        userBriefResp `json:"user_b"`
	MessageCount int64         `json:"message_count"`
	LastContent  string        `json:"last_content"`
	LastImage    string        `json:"last_image"`
	LastAt       string        `json:"last_at"`
	CreatedAt    string        `json:"created_at"`
}

func (a *api) pmConversations(c *httpapi.Ctx) error {
	page, pageSize, offset := paged(c, 100, 20)
	keyword := strings.TrimSpace(strParam(c, "keyword", ""))
	rows, total, err := a.admin.AdminPMConversations(c.R.Context(), keyword, offset, pageSize)
	if err != nil {
		return internal(c, err)
	}
	list := make([]adminConversationResp, 0, len(rows))
	for _, conv := range rows {
		list = append(list, adminConversationResp{
			ID: conv.ID, UserA: briefOf(conv.UserA), UserB: briefOf(conv.UserB),
			MessageCount: conv.MessageCount, LastContent: conv.LastContent,
			LastImage: conv.LastImage, LastAt: conv.LastAt, CreatedAt: conv.CreatedAt,
		})
	}
	c.OK(map[string]any{"list": list, "total": total, "page": page, "page_size": pageSize})
	return nil
}

type adminPMMessageResp struct {
	ID         int64  `json:"id"`
	ConvID     int64  `json:"conv_id"`
	FromUser   int64  `json:"from_user"`
	ToUser     int64  `json:"to_user"`
	FromName   string `json:"from_name"`
	ToName     string `json:"to_name"`
	Content    string `json:"content"`
	Image      string `json:"image"`
	MsgType    string `json:"msg_type"`
	Video      string `json:"video"`
	IsRecalled int64  `json:"is_recalled"`
	CreatedAt  string `json:"created_at"`
}

func (a *api) pmMessages(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	convID := intParam(c, "conv_id", 0)
	if convID <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	conv, err := a.pm.GetConversation(ctx, convID)
	if err != nil {
		return internal(c, err)
	}
	if conv == nil {
		return httpapi.BadRequest("会话不存在")
	}
	page, pageSize, offset := paged(c, 100, 20)
	keyword := strings.TrimSpace(strParam(c, "keyword", ""))
	rows, total, err := a.admin.AdminPMMessages(ctx, convID, keyword, offset, pageSize)
	if err != nil {
		return internal(c, err)
	}
	list := make([]adminPMMessageResp, 0, len(rows))
	for _, m := range rows {
		msgType := m.MsgType
		if m.Video != "" {
			msgType = "video"
		}
		list = append(list, adminPMMessageResp{
			ID: m.ID, ConvID: m.ConvID, FromUser: m.FromUser, ToUser: m.ToUser,
			FromName: m.FromName, ToName: m.ToName, Content: m.Content, Image: m.Image,
			MsgType: msgType, Video: m.Video, IsRecalled: m.IsRecalled, CreatedAt: m.CreatedAt,
		})
	}
	c.OK(map[string]any{"list": list, "total": total, "page": page, "page_size": pageSize})
	return nil
}

func (a *api) pmMessageDelete(c *httpapi.Ctx) error {
	id := intParam(c, "id", 0)
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	ok, err := a.admin.DeletePMMessage(c.R.Context(), id)
	if err != nil {
		return internal(c, err)
	}
	if !ok {
		return httpapi.BadRequest("消息不存在")
	}
	c.OK(map[string]any{"ok": true, "deleted": 1})
	return nil
}

func (a *api) pmClear(c *httpapi.Ctx) error {
	convID := intParam(c, "conv_id", 0)
	if convID <= 0 {
		return httpapi.BadRequest("请选择会话")
	}
	n, err := a.admin.ClearPMConversation(c.R.Context(), convID)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"deleted": n})
	return nil
}
