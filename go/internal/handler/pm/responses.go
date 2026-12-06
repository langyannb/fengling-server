package pmhandler

import "github.com/fengling/share-server/internal/store"

type userBriefResp struct {
	ID       int64    `json:"id"`
	Username string   `json:"username"`
	Nickname string   `json:"nickname"`
	Avatar   string   `json:"avatar"`
	Tags     []string `json:"tags"`
}

type otherResp struct {
	ID        int64    `json:"id"`
	Username  string   `json:"username"`
	Nickname  string   `json:"nickname"`
	Avatar    string   `json:"avatar"`
	Bio       string   `json:"bio"`
	Role      string   `json:"role"`
	CreatedAt string   `json:"created_at"`
	Tags      []string `json:"tags"`
}

type pmMessageResp struct {
	ID            int64  `json:"id"`
	ConvID        int64  `json:"conv_id"`
	UserID        int64  `json:"user_id"`
	ToUser        int64  `json:"to_user"`
	Content       string `json:"content"`
	Image         string `json:"image"`
	ImageW        int64  `json:"image_w"`
	ImageH        int64  `json:"image_h"`
	MsgType       string `json:"msg_type"`
	Video         string `json:"video"`
	VideoW        int64  `json:"video_w"`
	VideoH        int64  `json:"video_h"`
	VideoDuration int64  `json:"video_duration"`
	VideoSize     int64  `json:"video_size"`
	IsRecalled    int64  `json:"is_recalled"`
	Mine          int64  `json:"mine"`
	CreatedAt     string `json:"created_at"`
}

type conversationResp struct {
	ConvID        int64          `json:"conv_id"`
	User          userBriefResp  `json:"user"`
	Last          *pmMessageResp `json:"last"`
	LastTime      string         `json:"last_time"`
	Unread        int64          `json:"unread"`
	FirstUnreadID int64          `json:"first_unread_id"`
}

func toUserBrief(u store.UserBrief) userBriefResp {
	return userBriefResp{
		ID: u.ID, Username: u.Username,
		Nickname: briefName(u.Nickname, u.Username),
		Avatar:   u.Avatar, Tags: userTags(u.Tags),
	}
}

func toPMResp(m store.PMMessage, meID int64) pmMessageResp {
	recalled := m.IsRecalled == 1
	msgType := m.MsgType
	if msgType == "" && m.Video != "" {
		msgType = "video"
	}
	r := pmMessageResp{
		ID: m.ID, ConvID: m.ConvID, UserID: m.FromUser, ToUser: m.ToUser,
		IsRecalled: m.IsRecalled, CreatedAt: m.CreatedAt,
		Mine: boolInt(m.FromUser == meID),
	}
	if recalled {
		return r
	}
	r.Content, r.Image, r.ImageW, r.ImageH = m.Content, m.Image, m.ImageW, m.ImageH
	r.MsgType = msgType
	r.Video, r.VideoW, r.VideoH = m.Video, m.VideoW, m.VideoH
	r.VideoDuration, r.VideoSize = m.VideoDuration, m.VideoSize
	return r
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
