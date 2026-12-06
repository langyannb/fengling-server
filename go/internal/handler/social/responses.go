package socialhandler

import (
	"context"
	"strconv"
	"time"

	"github.com/fengling/share-server/internal/store"
)

type lastMessageResp struct {
	ID            int64  `json:"id"`
	UserID        int64  `json:"user_id"`
	Nickname      string `json:"nickname"`
	Content       string `json:"content"`
	Image         string `json:"image"`
	MsgType       string `json:"msg_type"`
	Video         string `json:"video"`
	VideoW        int64  `json:"video_w"`
	VideoH        int64  `json:"video_h"`
	VideoDuration int64  `json:"video_duration"`
	CreatedAt     string `json:"created_at"`
}

type groupResp struct {
	ID            int64            `json:"id"`
	Name          string           `json:"name"`
	Icon          string           `json:"icon"`
	Description   string           `json:"description"`
	Notice        string           `json:"notice"`
	MemberCount   int64            `json:"member_count"`
	IsMember      int64            `json:"is_member"`
	MessageCount  int64            `json:"message_count"`
	SortOrder     int64            `json:"sort_order"`
	IsActive      int64            `json:"is_active"`
	AllMuted      int64            `json:"all_muted"`
	CreatedAt     string           `json:"created_at"`
	Muted         int64            `json:"muted"`
	Unread        int64            `json:"unread"`
	FirstUnreadID int64            `json:"first_unread_id"`
	LastMessage   *lastMessageResp `json:"last_message"`
	LastTime      string           `json:"last_time"`
	AtMe          int64            `json:"at_me"`
	AtMeFirst     int64            `json:"at_me_first"`
	AtAll         int64            `json:"at_all"`
	AtAllFirst    int64            `json:"at_all_first"`
}

type groupAdminResp struct {
	ID       int64   `json:"id"`
	Nickname *string `json:"nickname"`
	Username string  `json:"username"`
}

type groupDetailResp struct {
	Group  groupResp        `json:"group"`
	Notice string           `json:"notice"`
	Admins []groupAdminResp `json:"admins"`
}

type messageResp struct {
	ID            int64    `json:"id"`
	GroupID       int64    `json:"group_id"`
	GroupName     string   `json:"group_name"`
	UserID        int64    `json:"user_id"`
	Nickname      string   `json:"nickname"`
	Avatar        string   `json:"avatar"`
	Role          string   `json:"role"`
	Tags          []string `json:"tags"`
	MsgType       string   `json:"msg_type"`
	Content       string   `json:"content"`
	Image         string   `json:"image"`
	ImageW        int64    `json:"image_w"`
	ImageH        int64    `json:"image_h"`
	Video         string   `json:"video"`
	VideoW        int64    `json:"video_w"`
	VideoH        int64    `json:"video_h"`
	VideoDuration int64    `json:"video_duration"`
	VideoSize     int64    `json:"video_size"`
	At            []int64  `json:"at"`
	QuoteID       int64    `json:"quote_id"`
	QuoteNickname string   `json:"quote_nickname"`
	QuoteContent  string   `json:"quote_content"`
	IsRecalled    int64    `json:"is_recalled"`
	CreatedAt     string   `json:"created_at"`
	TimeText      string   `json:"time_text"`
}

type memberResp struct {
	ID         int64    `json:"id"`
	Username   string   `json:"username"`
	Nickname   string   `json:"nickname"`
	Avatar     string   `json:"avatar"`
	Tags       []string `json:"tags"`
	Role       string   `json:"role"`
	GroupRole  string   `json:"group_role"`
	JoinedAt   string   `json:"joined_at"`
	GlobalRole string   `json:"global_role"`
	IsAdmin    int64    `json:"is_admin"`
	Muted      int64    `json:"muted"`
	MuteLeft   string   `json:"mute_left"`
	MuteReason string   `json:"mute_reason"`
}

type imageResp struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Nickname  string `json:"nickname"`
	Username  string `json:"username"`
	Avatar    string `json:"avatar"`
	Image     string `json:"image"`
	ImageW    int64  `json:"image_w"`
	ImageH    int64  `json:"image_h"`
	CreatedAt string `json:"created_at"`
}

func (a *api) buildGroups(ctx context.Context, base []store.Group, userID int64) ([]groupResp, error) {
	ids := make([]int64, 0, len(base))
	for _, g := range base {
		ids = append(ids, g.ID)
	}
	memberCounts, messageCounts, err := a.social.GroupCounts(ctx, ids)
	if err != nil {
		return nil, err
	}
	memberGroups, err := a.social.MemberGroupIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	mutedGroups, err := a.social.MutedGroupIDs(ctx, userID)
	if err != nil {
		return nil, err
	}
	unread, err := a.social.UnreadMap(ctx, userID)
	if err != nil {
		return nil, err
	}
	mentions, err := a.social.MentionMap(ctx, userID)
	if err != nil {
		return nil, err
	}
	lasts, err := a.social.LastMessages(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]groupResp, 0, len(base))
	for _, g := range base {
		gr := groupResp{
			ID: g.ID, Name: g.Name, Icon: g.Icon, Description: g.Description, Notice: g.Notice,
			MemberCount: memberCounts[g.ID], MessageCount: messageCounts[g.ID],
			SortOrder: g.SortOrder, IsActive: g.IsActive, AllMuted: g.AllMuted, CreatedAt: g.CreatedAt,
		}
		if memberGroups[g.ID] {
			gr.IsMember = 1
		}
		if mutedGroups[g.ID] {
			gr.Muted = 1
		}
		if u, ok := unread[g.ID]; ok {
			gr.Unread, gr.FirstUnreadID = int64(u.Count), u.FirstID
		}
		if m, ok := mentions[g.ID]; ok {
			gr.AtMe, gr.AtMeFirst, gr.AtAll, gr.AtAllFirst = m.AtMe, m.AtMeFirst, m.AtAll, m.AtAllFirst
		}
		if lm := lasts[g.ID]; lm != nil {
			gr.LastMessage = &lastMessageResp{
				ID: lm.ID, UserID: lm.UserID,
				Nickname: displayName(lm.UserID, lm.Nickname, lm.Username),
				Content:  lm.Content, Image: lm.Image, MsgType: lm.MsgType,
				Video: lm.Video, VideoW: lm.VideoW, VideoH: lm.VideoH,
				VideoDuration: lm.VideoDuration, CreatedAt: lm.CreatedAt,
			}
			gr.LastTime = lm.CreatedAt
		}
		out = append(out, gr)
	}
	return out, nil
}

func toMessageResp(m store.Message, quotes map[int64]store.Quote) messageResp {
	recalled := m.IsRecalled == 1
	r := messageResp{
		ID: m.ID, GroupID: m.GroupID, UserID: m.UserID,
		Nickname: displayName(m.UserID, m.Nickname, ""), Avatar: m.Avatar,
		Role: m.Role, Tags: userTags(m.Tags), MsgType: m.MsgType,
		At: parseAtUsers(m.AtUsers), QuoteID: m.QuoteID,
		IsRecalled: m.IsRecalled, CreatedAt: m.CreatedAt, TimeText: timeText(m.CreatedAt),
		GroupName: m.GroupName,
	}
	if r.Role == "" {
		r.Role = "user"
	}
	if recalled {
		return r
	}
	r.Content, r.Image, r.ImageW, r.ImageH = m.Content, m.Image, m.ImageW, m.ImageH
	r.Video, r.VideoW, r.VideoH = m.Video, m.VideoW, m.VideoH
	r.VideoDuration, r.VideoSize = m.VideoDuration, m.VideoSize
	if m.QuoteID > 0 {
		if q, ok := quotes[m.QuoteID]; ok {
			r.QuoteNickname, r.QuoteContent = q.Nickname, q.Content
		}
	}
	return r
}

func timeText(created string) string {
	t, err := time.ParseInLocation("2006-01-02 15:04:05", created, time.Local)
	if err != nil {
		t = time.Now()
	}
	return t.Format("15:04")
}

func toMemberResp(m store.Member, mute *store.MuteState) memberResp {
	r := memberResp{
		ID: m.ID, Username: m.Username,
		Nickname: displayName(m.ID, m.Nickname, m.Username),
		Avatar:   m.Avatar, Tags: userTags(m.Tags),
		Role: m.GroupRole, GroupRole: m.GroupRole, JoinedAt: m.JoinedAt,
		GlobalRole: m.GlobalRole,
	}
	if r.GlobalRole == "" {
		r.GlobalRole = "user"
	}
	if r.GlobalRole == "admin" {
		r.IsAdmin = 1
	}
	if mute != nil {
		r.Muted = 1
		r.MuteLeft = mute.LeftText(time.Now())
		r.MuteReason = mute.Reason
	}
	return r
}

func toImageResp(img store.GroupImage) imageResp {
	nick := img.Nickname
	if nick == "" {
		nick = "用户" + strconv.FormatInt(img.UserID, 10)
	}
	return imageResp{
		ID: img.ID, UserID: img.UserID, Nickname: nick, Username: img.Username,
		Avatar: img.Avatar, Image: img.Image, ImageW: img.ImageW, ImageH: img.ImageH,
		CreatedAt: img.CreatedAt,
	}
}
