package socialhandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) images(c *httpapi.Ctx) error {
	ctx := c.R.Context()
	gid := int64(c.Int("group_id", 0))
	if gid <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	g, err := a.social.GetGroup(ctx, gid)
	if err != nil {
		return internal(c, err)
	}
	if g == nil || g.IsActive != 1 {
		return httpapi.BadRequest("群组不存在或已停用")
	}
	page := c.Int("page", 1)
	if page < 1 {
		page = 1
	}
	pageSize := c.Int("page_size", 30)
	if pageSize < 1 {
		pageSize = 1
	}
	if pageSize > 60 {
		pageSize = 60
	}
	rows, total, err := a.social.ListImages(ctx, gid, (page-1)*pageSize, pageSize)
	if err != nil {
		return internal(c, err)
	}
	list := make([]imageResp, 0, len(rows))
	for _, img := range rows {
		list = append(list, toImageResp(img))
	}
	c.OK(map[string]any{
		"list": list, "page": page, "page_size": pageSize, "total": total,
		"has_more": (page-1)*pageSize+len(list) < total,
	})
	return nil
}
