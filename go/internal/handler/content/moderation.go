package contenthandler

import "github.com/fengling/share-server/internal/httpapi"

func (a *api) crashReports(c *httpapi.Ctx) error {
	rows, err := a.admin.ListCrashReports(c.R.Context(), 100)
	if err != nil {
		return internal(c, err)
	}
	c.OK(rows)
	return nil
}

func (a *api) harmReports(c *httpapi.Ctx) error {
	rows, err := a.admin.ListHarmReports(c.R.Context(), 200)
	if err != nil {
		return internal(c, err)
	}
	c.OK(rows)
	return nil
}

func (a *api) harmReportDelete(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	if err := a.admin.DeleteHarmReport(c.R.Context(), id); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}

func (a *api) harmReportStatus(c *httpapi.Ctx) error {
	id := int64(c.Int("id", 0))
	if id <= 0 {
		return httpapi.BadRequest("参数错误")
	}
	status := int64(0)
	if c.Int("status", 0) == 1 {
		status = 1
	}
	if err := a.admin.SetHarmReportStatus(c.R.Context(), id, status); err != nil {
		return internal(c, err)
	}
	c.OK(nil)
	return nil
}
