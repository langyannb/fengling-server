package adminlotteryhandler

import (
	"strings"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type codeResp struct {
	ID           int64  `json:"id"`
	PrizeID      int64  `json:"prize_id"`
	PrizeName    string `json:"prize_name"`
	CardType     string `json:"card_type"`
	Code         string `json:"code"`
	Status       string `json:"status"`
	UserID       int64  `json:"user_id"`
	UserNickname string `json:"user_nickname"`
	UsedAt       string `json:"used_at"`
	CreatedAt    string `json:"created_at"`
}

func (a *api) codes(c *httpapi.Ctx) error {
	page, pageSize, offset := paged(c, 100, 20)
	status := strings.TrimSpace(c.String("status", "all"))
	switch status {
	case "all", "unused", "used":
	default:
		return httpapi.BadRequest("参数错误")
	}
	f := store.AdminCodeFilter{
		PrizeID: int64(c.Int("prize_id", 0)),
		Status:  status,
		Keyword: trim(c.String("keyword", "")),
		Offset:  offset,
		Limit:   pageSize,
	}
	rows, total, unused, used, err := a.admin.ListAdminCodes(c.R.Context(), f)
	if err != nil {
		return internal(c, err)
	}
	list := make([]codeResp, 0, len(rows))
	for _, code := range rows {
		list = append(list, codeResp{
			ID: code.ID, PrizeID: code.PrizeID, PrizeName: code.PrizeName, CardType: code.CardType,
			Code: code.Code, Status: code.Status, UserID: code.UserID,
			UserNickname: code.UserNickname, UsedAt: code.UsedAt, CreatedAt: code.CreatedAt,
		})
	}
	c.OK(map[string]any{
		"list": list, "total": total, "page": page, "page_size": pageSize,
		"unused": unused, "used": used,
	})
	return nil
}

func (a *api) codesImport(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	prizeID := int64(c.Int("prize_id", 0))
	if prizeID <= 0 {
		return httpapi.BadRequest("请选择奖项")
	}
	exists, err := a.admin.GetPrizeExists(ctx, prizeID)
	if err != nil {
		return internal(c, err)
	}
	if !exists {
		return httpapi.BadRequest("奖项不存在")
	}
	text := c.String("text", "")
	lines := strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' })
	valid := []string{}
	seen := map[string]bool{}
	invalid, fileDup := 0, 0
	for _, line := range lines {
		code := strings.TrimSpace(line)
		if code == "" {
			continue
		}
		if !codeRe.MatchString(code) {
			invalid++
			continue
		}
		if seen[code] {
			fileDup++
			continue
		}
		seen[code] = true
		valid = append(valid, code)
	}
	added, err := a.admin.ImportCodes(ctx, prizeID, valid)
	if err != nil {
		return internal(c, err)
	}
	left, err := a.admin.CountPrizeUnused(ctx, prizeID)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{
		"added": added, "duplicate": fileDup + (len(valid) - added),
		"invalid": invalid, "left": left,
	})
	return nil
}

func (a *api) codesDelete(c *httpapi.Ctx) error {
	prizeID := int64(c.Int("prize_id", 0))
	status := strings.TrimSpace(c.String("status", ""))
	switch status {
	case "all", "used", "unused":
	default:
		// Deliberate B10 fix: PHP treats every value except "all" as "unused",
		// so passing "used" deleted unused codes. Require the literal value.
		return httpapi.BadRequest("参数错误")
	}
	if status == "all" && prizeID <= 0 {
		return httpapi.BadRequest("请选择奖项")
	}
	deleted, err := a.admin.DeleteCodes(c.R.Context(), prizeID, status)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"deleted": deleted})
	return nil
}
