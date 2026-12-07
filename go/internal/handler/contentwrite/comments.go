package contentwritehandler

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

// commentRateSeconds is the gap between two submissions by the same user.
const commentRateSeconds = 60

func (a *api) commentAdd(c *httpapi.Ctx) error {
	appID := int64(c.Int("app_id", 0))
	if appID <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	ctx := c.R.Context()
	exists, err := a.store.AppExists(ctx, appID)
	if err != nil {
		return internal(c, err)
	}
	if !exists {
		return httpapi.BadRequest("软件不存在")
	}
	content := strings.TrimSpace(c.String("content", ""))
	if content == "" {
		return httpapi.BadRequest("评论内容不能为空")
	}
	if utf8.RuneCountInString(content) > 1000 {
		return httpapi.BadRequest("评论内容不能超过 1000 字")
	}
	var rating *int64
	if raw := strings.TrimSpace(c.String("rating", "")); raw != "" {
		v := int64(c.Int("rating", 0))
		if v < 1 || v > 5 {
			return httpapi.BadRequest("评分必须是 1-5")
		}
		rating = &v
	}
	recent, err := a.comment.CountRecentComments(ctx, c.User.ID, commentRateSeconds)
	if err != nil {
		return internal(c, err)
	}
	if recent > 0 {
		return httpapi.NewError(429, "提交太频繁，请稍后再试")
	}
	id, err := a.comment.UpsertComment(ctx, appID, c.User.ID, content, rating)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"id": id})
	return nil
}

func (a *api) commentDelete(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	ctx := c.R.Context()
	owner, err := a.comment.CommentOwner(ctx, id)
	if errors.Is(err, store.ErrCommentNotFound) {
		return httpapi.BadRequest("评论不存在")
	}
	if err != nil {
		return internal(c, err)
	}
	if owner != c.User.ID && !c.User.IsAdmin() {
		return httpapi.NewError(403, "没有权限删除该评论")
	}
	if err := a.comment.DeleteComment(ctx, id); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
