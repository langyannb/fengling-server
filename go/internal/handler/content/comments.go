package contenthandler

import (
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type commentResp struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Nickname  string `json:"nickname"`
	Avatar    string `json:"avatar"`
	Rating    *int64 `json:"rating"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type adminCommentResp struct {
	commentResp
	AppID     int64  `json:"app_id"`
	AppName   string `json:"app_name"`
	IsDeleted int64  `json:"is_deleted"`
}

func toCommentResp(c store.Comment) commentResp {
	return commentResp{
		ID: c.ID, UserID: c.UserID, Nickname: c.Nickname, Avatar: c.Avatar,
		Rating: c.Rating, Content: c.Content, CreatedAt: c.CreatedAt,
	}
}

func toCommentRespList(list []store.Comment) []commentResp {
	out := make([]commentResp, 0, len(list))
	for _, c := range list {
		out = append(out, toCommentResp(c))
	}
	return out
}

// pageParams mirrors max(1, page) + clamp(1, maxSize, page_size), page_size
// defaulting to 20.
func pageParams(c *httpapi.Ctx, maxSize int) (page, size int) {
	page = c.Int("page", 1)
	if page < 1 {
		page = 1
	}
	size = c.Int("page_size", 20)
	if size < 1 {
		size = 1
	}
	if size > maxSize {
		size = maxSize
	}
	return page, size
}

func (a *api) comments(c *httpapi.Ctx) error {
	appID := int64(c.Int("app_id", 0))
	if appID <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	page, size := pageParams(c, 50)
	ctx := c.R.Context()
	list, total, err := a.comment.ListComments(ctx, appID, page, size)
	if err != nil {
		return internal(c, err)
	}
	avg, err := a.comment.AvgRating(ctx, appID)
	if err != nil {
		return internal(c, err)
	}
	var mine any // null unless the caller is logged in and has a comment
	if c.User != nil {
		row, err := a.comment.MyComment(ctx, appID, c.User.ID)
		if err != nil {
			return internal(c, err)
		}
		if row != nil {
			mine = toCommentResp(*row)
		}
	}
	c.OK(map[string]any{
		"list":       toCommentRespList(list),
		"total":      total,
		"avg_rating": avg,
		"my_comment": mine,
	})
	return nil
}

func (a *api) commentAdminList(c *httpapi.Ctx) error {
	page, size := pageParams(c, 100)
	list, total, err := a.comment.ListAdminComments(c.R.Context(),
		int64(c.Int("app_id", 0)), strings.TrimSpace(c.String("keyword", "")), page, size)
	if err != nil {
		return internal(c, err)
	}
	rows := make([]adminCommentResp, 0, len(list))
	for _, c := range list {
		rows = append(rows, adminCommentResp{
			commentResp: toCommentResp(c), AppID: c.AppID, AppName: c.AppName, IsDeleted: c.IsDeleted,
		})
	}
	c.OK(map[string]any{"list": rows, "total": total, "page": page, "page_size": size})
	return nil
}
