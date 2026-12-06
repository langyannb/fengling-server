package adminlotteryhandler

import "github.com/fengling/share-server/internal/httpapi"

type drawResp struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Nickname  string `json:"nickname"`
	Username  string `json:"username"`
	PrizeName string `json:"prize_name"`
	CardType  string `json:"card_type"`
	Code      string `json:"code"`
	CreatedAt string `json:"created_at"`
}

func (a *api) draws(c *httpapi.Ctx) error {
	page, pageSize, offset := paged(c, 100, 20)
	rows, total, err := a.admin.ListAdminDraws(c.R.Context(),
		int64(c.Int("prize_id", 0)), trim(c.String("keyword", "")), offset, pageSize)
	if err != nil {
		return internal(c, err)
	}
	list := make([]drawResp, 0, len(rows))
	for _, d := range rows {
		list = append(list, drawResp{
			ID: d.ID, UserID: d.UserID, Nickname: d.Nickname, Username: d.Username,
			PrizeName: d.PrizeName, CardType: d.CardType, Code: d.Code, CreatedAt: d.CreatedAt,
		})
	}
	c.OK(map[string]any{"list": list, "total": total, "page": page, "page_size": pageSize})
	return nil
}
