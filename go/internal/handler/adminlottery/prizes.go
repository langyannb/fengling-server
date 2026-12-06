package adminlotteryhandler

import (
	"errors"
	"unicode/utf8"

	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/store"
)

type prizeResp struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	CardType    string `json:"card_type"`
	Description string `json:"description"`
	SortOrder   int64  `json:"sort_order"`
	Weight      int64  `json:"weight"`
	IsActive    int64  `json:"is_active"`
	Total       int64  `json:"total"`
	Used        int64  `json:"used"`
	Left        int64  `json:"left"`
	CreatedAt   string `json:"created_at"`
}

func (a *api) prizes(c *httpapi.Ctx) error {
	rows, err := a.admin.ListAdminPrizes(c.R.Context())
	if err != nil {
		return internal(c, err)
	}
	list := make([]prizeResp, 0, len(rows))
	for _, p := range rows {
		list = append(list, prizeResp{
			ID: p.ID, Name: p.Name, CardType: p.CardType, Description: p.Description,
			SortOrder: p.SortOrder, Weight: p.Weight, IsActive: p.IsActive,
			Total: p.Total, Used: p.Used, Left: p.Left, CreatedAt: p.CreatedAt,
		})
	}
	c.OK(map[string]any{"list": list})
	return nil
}

func (a *api) prizeSave(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	id := int64(c.Int("id", 0))
	name := trim(c.String("name", ""))
	cardType := trim(c.String("card_type", "通用"))
	description := trim(c.String("description", ""))
	sortOrder := int64(c.Int("sort_order", 0))
	isActive := int64(0)
	if c.Int("is_active", 1) == 1 {
		isActive = 1
	}
	weight := int64(c.Int("weight", 100))
	if weight < 0 {
		weight = 0
	}
	if weight > 1000 {
		return httpapi.BadRequest("奖项权重不能超过 1000")
	}
	if name == "" {
		return httpapi.BadRequest("奖项名称不能为空")
	}
	if utf8.RuneCountInString(name) > 50 {
		return httpapi.BadRequest("奖项名称不能超过 50 个字")
	}
	if cardType == "" {
		cardType = "通用"
	}
	if utf8.RuneCountInString(cardType) > 20 {
		return httpapi.BadRequest("卡密类型不能超过 20 个字")
	}
	if description != "" && utf8.RuneCountInString(description) > 255 {
		return httpapi.BadRequest("描述不能超过 255 个字")
	}
	exists, err := a.admin.PrizeNameExists(ctx, name, id)
	if err != nil {
		return internal(c, err)
	}
	if exists {
		return httpapi.BadRequest("奖项名称已存在")
	}
	input := store.LotteryPrizeInput{
		ID: id, Name: name, CardType: cardType, Description: description,
		SortOrder: sortOrder, IsActive: isActive, Weight: weight,
	}
	if id > 0 {
		if err := a.admin.UpdatePrize(ctx, input); err != nil && !errors.Is(err, store.ErrNotFound) {
			return internal(c, err)
		}
		c.OK(map[string]any{"id": id, "weight": weight})
		return nil
	}
	newID, err := a.admin.CreatePrize(ctx, input)
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"id": newID})
	return nil
}

func (a *api) prizeDelete(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	draws, err := a.admin.PrizeDrawCount(c.R.Context(), id)
	if err != nil {
		return internal(c, err)
	}
	if draws > 0 {
		return httpapi.BadRequest("该奖项已有用户中奖, 不能删除")
	}
	codes, err := a.admin.DeletePrize(c.R.Context(), id)
	if errors.Is(err, store.ErrPrizeHasDraws) {
		return httpapi.BadRequest("该奖项已有用户中奖, 不能删除")
	}
	if err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"deleted_codes": codes})
	return nil
}
