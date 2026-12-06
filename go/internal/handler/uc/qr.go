package uchandler

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/fengling/share-server/internal/httpapi"
)

// ucError is the internal result shape UcDrive methods return.
type ucError struct {
	code    int
	msg     string
	needPwd bool
}

func (e *ucError) Error() string { return e.msg }

func (a *api) qrCreate(c *httpapi.Ctx) error {
	ctx, cancel := context.WithTimeout(c.R.Context(), 30*time.Second)
	defer cancel()
	d := a.drive
	ts := nowMillis()
	resp := d.req(ctx, http.MethodPost,
		d.CASBase+"/getTokenForQrcodeLogin?__dt=792565&__t="+ts,
		casHeaders(),
		formBody(url.Values{"client_id": {ucClientID}, "v": {"1.2"}, "request_id": {ts}}), "")
	if resp.err != nil {
		return httpapi.NewError(502, "UC 登录接口无响应 (HTTP 0)")
	}
	j, ok := jsonObj(resp.body)
	if !ok {
		return httpapi.NewError(502, "UC 登录接口无响应 (HTTP "+itoa(resp.status)+")")
	}
	if intField(j, "status") != 2000000 {
		msg := strField(j, "message")
		if msg == "" {
			msg = "未知"
		}
		return httpapi.NewError(502, "获取二维码失败："+msg)
	}
	token := strField(objField(objField(j, "data"), "members"), "token")
	if token == "" {
		return httpapi.NewError(502, "二维码 token 为空")
	}
	qr := "https://su.uc.cn/1_n0ZCv?uc_param_str=dsdnfrpfbivesscpgimibtbmnijblauputogpintnwktprchmt" +
		"&token=" + token + "&client_id=" + ucClientID +
		"&uc_biz_str=" + url.QueryEscape("S:custom|C:titlebar_fix")
	c.OK(map[string]any{"token": token, "qr_url": qr, "expires_in": 600})
	return nil
}

func (a *api) qrPoll(c *httpapi.Ctx) error {
	ctx, cancel := context.WithTimeout(c.R.Context(), 30*time.Second)
	defer cancel()
	d := a.drive
	token := c.String("token", "")
	if token == "" {
		return httpapi.NewError(400, "缺少 token")
	}
	ts := nowMillis()
	resp := d.req(ctx, http.MethodPost, d.CASBase+"/getServiceTicketByQrcodeToken", casHeaders(),
		formBody(url.Values{"client_id": {ucClientID}, "v": {"1.2"}, "request_id": {ts}, "token": {token}}), "")
	if resp.err != nil {
		return httpapi.NewError(502, "轮询接口无响应 (HTTP 0)")
	}
	j, ok := jsonObj(resp.body)
	if !ok {
		return httpapi.NewError(502, "轮询接口无响应 (HTTP "+itoa(resp.status)+")")
	}
	st := intField(j, "status")
	if st != 2000000 {
		msg := strField(j, "message")
		state := "waiting"
		if strings.Contains(strings.ToLower(msg), "scan") || st == 4000101 {
			state = "scanned"
		}
		c.OK(map[string]any{"state": state, "uc_status": st, "msg": msg})
		return nil
	}
	members := objField(objField(j, "data"), "members")
	ticket := strField(members, "ticket")
	if ticket == "" {
		ticket = strField(members, "service_ticket")
	}
	if ticket == "" {
		c.OK(map[string]any{"state": "waiting", "msg": "尚未确认"})
		return nil
	}
	cookie := d.ticketToCookie(ctx, ticket)
	if cookie == "" {
		return httpapi.NewError(502, "换取 Cookie 失败，请重试")
	}
	info := d.fetchUserInfo(ctx, cookie)
	au := auth{Cookie: cookie, TS: time.Now().Unix(), Nickname: info.Nickname, Account: info.Account}
	if err := d.saveAuth(ctx, au); err != nil {
		return internal(c, err)
	}
	c.OK(map[string]any{"state": "ok", "nickname": info.Nickname})
	return nil
}

// ticketToCookie walks the UC pages so every Set-Cookie (ctoken, __puus, …)
// lands in the jar, then verifies with /user/info.
func (d *Drive) ticketToCookie(ctx context.Context, ticket string) string {
	jar := cookieJar{}
	steps := []string{
		d.WebBase + "/account/info?st=" + url.QueryEscape(ticket),
		d.WebBase + "/",
		d.WebBase + "/main",
		d.WebBase + "/account/setting",
		d.WebBase + "/list",
	}
	for _, step := range steps {
		cur := step
		for n := 0; cur != "" && n < 6; n++ {
			resp := d.noRedirectReq(ctx, http.MethodGet, cur, map[string]string{
				"user-agent": ucUserAgent,
				"accept":     "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8",
				"referer":    "https://drive.uc.cn/",
			}, nil, jar.String())
			if resp.err != nil {
				break
			}
			jar.absorb(resp.setCookie)
			if resp.status >= 300 && resp.status < 400 && resp.location != "" {
				if strings.HasPrefix(resp.location, "http") {
					cur = resp.location
				} else {
					cur = d.WebBase + resp.location
				}
			} else {
				break
			}
		}
	}
	ck := jar.String()
	resp := d.req(ctx, http.MethodGet, d.APIBase+"/user/info", apiHeaders(ck), nil, ck)
	if resp.err == nil {
		jar.absorb(resp.setCookie)
	}
	return jar.String()
}

func (d *Drive) noRedirectReq(ctx context.Context, method, rawURL string, headers map[string]string, body io.Reader, cookie string) httpResp {
	if cookie != "" {
		headers["Cookie"] = cookie
	}
	resp, err := d.NoRedirect.DoNoRedirect(ctx, method, rawURL, headers, body)
	if err != nil {
		return httpResp{err: err}
	}
	return httpResp{status: resp.Status, body: resp.Body, setCookie: resp.Cookies, location: resp.Location}
}

// userInfo is UcDrive::fetchUserInfo.
type userInfo struct {
	OK       bool
	Nickname string
	Account  string
}

func (d *Drive) fetchUserInfo(ctx context.Context, cookie string) userInfo {
	resp := d.req(ctx, http.MethodGet, d.APIBase+"/user/info", apiHeaders(cookie), nil, cookie)
	if resp.err != nil {
		return userInfo{}
	}
	j, ok := jsonObj(resp.body)
	if !ok || intField(j, "code") != 0 {
		return userInfo{}
	}
	data := objField(j, "data")
	nick := strField(data, "nickname")
	if nick == "" {
		nick = strField(data, "name")
	}
	return userInfo{OK: true, Nickname: nick, Account: strField(data, "mask_mobile")}
}

func itoa(n int) string { return strconv.Itoa(n) }
