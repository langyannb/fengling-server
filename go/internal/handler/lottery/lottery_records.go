package lotteryhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) records(c *httpapi.Ctx) error {
	page := c.Int("page", 1)
	if page < 1 {
		page = 1
	}
	pageSize := c.Int("page_size", 20)
	if pageSize < 1 {
		pageSize = 1
	}
	if pageSize > 50 {
		pageSize = 50
	}
	rows, total, err := a.lotto.ListLotteryRecords(c.R.Context(), c.User.ID, (page-1)*pageSize, pageSize)
	if err != nil {
		return internal(c, err)
	}
	list := make([]recordResp, 0, len(rows))
	for _, r := range rows {
		list = append(list, toRecordResp(r))
	}
	c.OK(map[string]any{"list": list, "total": total, "page": page, "page_size": pageSize})
	return nil
}
