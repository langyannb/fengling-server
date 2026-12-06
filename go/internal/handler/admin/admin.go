// Package adminhandler implements the first admin batch: groups/messages,
// notifications, private-message admin and user tags.
package adminhandler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	uploadhandler "github.com/fengling/share-server/internal/handler/upload"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/s3"
	"github.com/fengling/share-server/internal/store"
)

type api struct {
	store  store.Store
	social store.SocialStore
	pm     store.PMStore
	admin  store.AdminStore
	s3     *s3.Client
}

func Register(r *httpapi.Registry, st store.Store, client *s3.Client) {
	ss, ok := st.(store.SocialStore)
	if !ok {
		panic("store does not implement store.SocialStore")
	}
	pms, ok := st.(store.PMStore)
	if !ok {
		panic("store does not implement store.PMStore")
	}
	as, ok := st.(store.AdminStore)
	if !ok {
		panic("store does not implement store.AdminStore")
	}
	a := &api{store: st, social: ss, pm: pms, admin: as, s3: client}
	r.Register("admin_groups", a.groups)
	r.Register("admin_group_save", a.groupSave)
	r.Register("admin_group_delete", a.groupDelete)
	r.Register("admin_group_members", a.groupMembers)
	r.Register("admin_group_member_remove", a.groupMemberRemove)
	r.Register("admin_social_messages", a.socialMessages)
	r.Register("admin_social_message_delete", a.socialMessageDelete)
	r.Register("admin_social_message_clear", a.socialMessageClear)
	r.Register("admin_notify_send", a.notifySend)
	r.Register("admin_notification_list", a.notificationList)
	r.Register("admin_notification_delete", a.notificationDelete)
	r.Register("admin_pm_conversations", a.pmConversations)
	r.Register("admin_pm_messages", a.pmMessages)
	r.Register("admin_pm_message_delete", a.pmMessageDelete)
	r.Register("admin_pm_clear", a.pmClear)
	r.Register("admin_user_tags_set", a.userTagsSet)
	r.Register("admin_tags", a.tags)
	r.Register("admin_tag_preset_save", a.tagPresetSave)
	r.Register("admin_tag_preset_delete", a.tagPresetDelete)
}

func internal(c *httpapi.Ctx, err error) error {
	c.Log.Error("admin store error", "request_id", c.RequestID, "error", err)
	return httpapi.NewError(500, "服务器错误")
}

func isMultipart(c *httpapi.Ctx) bool {
	return strings.HasPrefix(strings.ToLower(c.R.Header.Get("Content-Type")), "multipart/")
}

// prepareForm parses multipart bodies once. JSON/query keep using Params.
func prepareForm(c *httpapi.Ctx) *httpapi.APIError {
	if !isMultipart(c) {
		return nil
	}
	if c.R.MultipartForm != nil {
		return nil
	}
	c.R.Body = http.MaxBytesReader(c.W, c.R.Body, 16<<20)
	if err := c.R.ParseMultipartForm(16 << 20); err != nil {
		return httpapi.BadRequest("读取表单失败")
	}
	return nil
}

func has(c *httpapi.Ctx, key string) bool {
	if isMultipart(c) && c.R.MultipartForm != nil {
		_, ok := c.R.MultipartForm.Value[key]
		return ok
	}
	return c.Has(key)
}

func strParam(c *httpapi.Ctx, key, def string) string {
	if isMultipart(c) {
		if c.R.MultipartForm != nil {
			if vs, ok := c.R.MultipartForm.Value[key]; ok && len(vs) > 0 {
				return vs[0]
			}
		}
		return def
	}
	return c.String(key, def)
}

func intParam(c *httpapi.Ctx, key string, def int64) int64 {
	if isMultipart(c) {
		v := strParam(c, key, "")
		if v == "" {
			return def
		}
		n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if err != nil {
			return 0
		}
		return n
	}
	return int64(c.Int(key, int(def)))
}

func paged(c *httpapi.Ctx, maxSize, defaultSize int) (page, pageSize, offset int) {
	page = int(intParam(c, "page", 1))
	if page < 1 {
		page = 1
	}
	pageSize = int(intParam(c, "page_size", int64(defaultSize)))
	if pageSize < 1 {
		pageSize = 1
	}
	if pageSize > maxSize {
		pageSize = maxSize
	}
	return page, pageSize, (page - 1) * pageSize
}

func tagArray(raw string) []string {
	out := []string{}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return out
	}
	for _, part := range strings.Split(raw, ",") {
		t := strings.TrimSpace(part)
		if t == "" || utf8.RuneCountInString(t) > 10 {
			continue
		}
		dup := false
		for _, seen := range out {
			if seen == t {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		out = append(out, t)
		if len(out) >= 5 {
			break
		}
	}
	return out
}

// normalizeTags mirrors user_tags_str(): [,，、] separators, <=10 chars,
// unique, max 5, returned as a comma-separated string.
func normalizeTags(raw string) string {
	repl := strings.NewReplacer("，", ",", "、", ",")
	parts := strings.Split(repl.Replace(raw), ",")
	out := []string{}
	for _, p := range parts {
		t := strings.TrimSpace(p)
		if t == "" || utf8.RuneCountInString(t) > 10 {
			continue
		}
		dup := false
		for _, seen := range out {
			if seen == t {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		out = append(out, t)
		if len(out) >= 5 {
			break
		}
	}
	return strings.Join(out, ",")
}

type userBriefResp struct {
	ID       int64    `json:"id"`
	Username string   `json:"username"`
	Nickname string   `json:"nickname"`
	Avatar   string   `json:"avatar"`
	Tags     []string `json:"tags"`
}

func briefOf(u store.UserBrief) userBriefResp {
	nick := strings.TrimSpace(u.Nickname)
	if nick == "" {
		nick = u.Username
	}
	return userBriefResp{ID: u.ID, Username: u.Username, Nickname: nick, Avatar: u.Avatar, Tags: []string{}}
}

func marshalStringList(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// processIcon validates and uploads one group icon from multipart.
func (a *api) processIcon(c *httpapi.Ctx) (string, *httpapi.APIError) {
	if c.R.MultipartForm == nil {
		return "", nil
	}
	files := c.R.MultipartForm.File["icon_file"]
	if len(files) == 0 {
		return "", nil
	}
	if a.s3 == nil || len(a.s3.Config().Missing()) > 0 {
		return "", httpapi.NewError(500, "对象存储未配置, 请联系管理员")
	}
	fh, err := files[0].Open()
	if err != nil {
		return "", httpapi.BadRequest("头像文件读取失败, 请重试")
	}
	defer fh.Close()
	data := make([]byte, 0, 64<<10)
	buf := make([]byte, 32<<10)
	total := 0
	for {
		n, err := fh.Read(buf)
		if n > 0 {
			total += n
			if total > 10<<20 {
				return "", httpapi.BadRequest("头像不能超过 10MB")
			}
			data = append(data, buf[:n]...)
		}
		if err != nil {
			break
		}
	}
	if len(data) == 0 {
		return "", httpapi.BadRequest("头像文件读取失败, 请重试")
	}
	info, err := uploadhandler.InspectImage(data)
	if err != nil {
		return "", httpapi.BadRequest("这不是一张有效的图片")
	}
	ext := strings.TrimPrefix(strings.ToLower(filepathExt(files[0].Filename)), ".")
	if !iconExtOK(info.Kind, ext) {
		return "", httpapi.BadRequest("只支持 jpg / png / gif / webp 图片")
	}
	out, cerr := uploadhandler.CompressImage(data, info, 256, 88)
	if cerr != nil {
		c.Log.Warn("group icon compression failed, using original", "request_id", c.RequestID, "error", cerr)
		out = data
	}
	key := uploadhandler.NewObjectKey("group_icons", uploadhandler.ImageExtension(info.MIME))
	url, err := a.s3.Put(c.R.Context(), key, out, info.MIME)
	if err != nil {
		c.Log.Error("s3 group icon upload", "request_id", c.RequestID, "error", err)
		return "", httpapi.BadRequest("头像上传失败, 请稍后重试")
	}
	return url, nil
}

func filepathExt(name string) string {
	if i := strings.LastIndexByte(name, '.'); i >= 0 {
		return name[i:]
	}
	return ""
}

func iconExtOK(kind, ext string) bool {
	switch kind {
	case "jpeg":
		return ext == "jpg" || ext == "jpeg"
	case "png", "gif", "webp":
		return ext == kind
	}
	return false
}
