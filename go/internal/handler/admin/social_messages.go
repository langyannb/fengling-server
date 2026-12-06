package adminhandler

import (
	"strings"

	socialhandler "github.com/fengling/share-server/internal/handler/social"
	"github.com/fengling/share-server/internal/httpapi"
)

func (a *api) socialMessages(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	page, pageSize, offset := paged(c, 100, 20)
	gid := intParam(c, "group_id", 0)
	keyword := strings.TrimSpace(strParam(c, "keyword", ""))
	rows, total, err := a.admin.ListAdminMessages(ctx, gid, keyword, offset, pageSize)
	if err != nil {
		return internal(c, err)
	}
	quoteIDs := []int64{}
	seen := map[int64]bool{}
	for _, m := range rows {
		if m.QuoteID > 0 && !seen[m.QuoteID] {
			seen[m.QuoteID] = true
			quoteIDs = append(quoteIDs, m.QuoteID)
		}
	}
	quotes, err := a.social.QuoteMessages(ctx, quoteIDs)
	if err != nil {
		return internal(c, err)
	}
	list := make([]socialhandler.PublicMessage, 0, len(rows))
	for _, m := range rows {
		list = append(list, socialhandler.PublicMessageView(m, quotes))
	}
	c.OK(map[string]any{"list": list, "total": total, "page": page, "page_size": pageSize})
	return nil
}

func (a *api) socialMessageDelete(c *httpapi.Ctx) error {
	id := intParam(c, "id", 0)
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if _, err := a.admin.DeleteSocialMessage(c.R.Context(), id); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"ok": true})
	return nil
}

func (a *api) socialMessageClear(c *httpapi.Ctx) error {
	gid := intParam(c, "group_id", 0)
	keyword := strings.TrimSpace(strParam(c, "keyword", ""))
	// Deliberate B9 safety change: PHP clears every group when no parameter is
	// supplied. Require at least one explicit scope instead.
	if gid <= 0 && keyword == "" {
		return httpapi.BadRequest("参数错误")
	}
	var groupPtr *int64
	if gid > 0 {
		groupPtr = &gid
	}
	n, err := a.admin.ClearSocialMessages(c.R.Context(), groupPtr, keyword)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"deleted": n})
	return nil
}
