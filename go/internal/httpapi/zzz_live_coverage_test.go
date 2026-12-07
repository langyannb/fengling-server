package httpapi_test

// Cross-action checks: every action answers 401 without a token, admin actions
// answer 403 for a normal user, actions with required parameters reject an
// empty request, and the run as a whole touches all 135 actions. The action
// names are the OpenAPI contract, so this stays in sync with actions.go.

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"testing"

	"github.com/fengling/share-server/internal/httpapi"
)

var liveRequired = map[string][]string{
	"admin_group_delete": {"id"}, "admin_group_member_remove": {"group_id", "user_id"},
	"admin_group_members": {"group_id"}, "admin_lottery_codes_import": {"prize_id", "text"},
	"admin_lottery_prize_delete": {"id"}, "admin_lottery_prize_save": {"name"},
	"admin_lottery_quota_reset": {"user_id"}, "admin_lottery_quota_set": {"user_id"},
	"admin_notify_send": {"title", "content"}, "admin_player_cache_delete": {"qiu_id"},
	"admin_player_cache_set": {"qiu_id"}, "admin_player_report_key_set": {"key"},
	"admin_pm_clear": {"conv_id"}, "admin_pm_message_delete": {"id"},
	"admin_pm_messages": {"conv_id"}, "admin_social_message_delete": {"id"},
	"admin_tag_preset_save": {"tag"},
	"admin_user_delete":     {"id"}, "admin_user_mute": {"user_id"},
	"admin_user_tags_set": {"user_id", "tags"}, "admin_user_unmute": {"user_id"},
	"app_create": {"name"}, "app_delete": {"id"}, "app_detail": {"id"}, "app_update": {"id"},
	"banner_delete": {"id"}, "banner_update": {"id"}, "category_create": {"name"},
	"comment_add": {"app_id", "content"}, "comment_delete": {"id"}, "comments": {"app_id"},
	"category_delete": {"id"}, "category_update": {"id"}, "contributor_create": {"qq"},
	"contributor_delete": {"id"}, "contributor_update": {"id"}, "crash_report": {"stack"},
	"email_verify": {"email", "code"}, "email_verify_send": {"captcha_token", "captcha_code"},
	"harm_report": {"content"}, "harm_report_delete": {"id"}, "harm_report_status": {"id", "status"},
	"link_click": {"id"}, "link_create": {"url"}, "link_delete": {"id"}, "link_update": {"id"},
	"login": {"username", "password"}, "notification_delete": {"id"}, "player_query": {"query"},
	"pm_read": {"conv_id"}, "pm_recall": {"id"},
	"register":       {"username", "password", "email", "code"},
	"reset_password": {"email", "code", "new_password"},
	"send_code":      {"email", "captcha_token", "captcha_code"},
	"social_group":   {"id"}, "social_group_allmute_set": {"group_id", "muted"},
	"social_group_images": {"group_id"}, "social_group_join": {"group_id"},
	"social_group_leave": {"group_id"}, "social_group_members": {"group_id"},
	"social_group_notice_set": {"group_id", "notice"}, "social_image_upload": {"file"},
	"social_messages": {"group_id"}, "social_mute_set": {"group_id", "muted"},
	"social_read": {"group_id"}, "social_recall": {"id"}, "social_send": {"group_id"},
	"social_video_upload": {"file"}, "uc_cookie_set": {"cookie"}, "uc_import": {"url"},
	"uc_qr_poll": {"token"}, "uc_resolve": {"url"}, "upload": {"file"}, "upload_apk": {"file"},
	"user_avatar": {"file"}, "user_password": {"old_password", "new_password"},
	"user_profile": {"user_id"}, "version_update": {"version"},
}

// Actions whose success path needs an external service (UC's CAS/API or the
// deprecated stream contract). They are still requested once above.
var liveSuccessAllowed = map[string]bool{
	"uc_qr_create": true, "uc_cookie_set": true, "uc_import": true,
	"uc_qr_poll": true, "uc_resolve": true, "stream": true,
}

func TestLiveCoverageAndAuth(t *testing.T) {
	env := openLiveEnv(t)
	actions := env.reg.Actions()

	t.Run("auth_guards", func(t *testing.T) {
		for _, a := range actions {
			needAuth := a.Admin || a.Auth == httpapi.AuthRequired
			if !needAuth {
				continue
			}
			rec := env.do(t, "GET", a.Name, "", "", "")
			if rec.status != http.StatusUnauthorized || rec.env.Code != 401 {
				t.Errorf("%s without token: status %d code %d body %s", a.Name, rec.status, rec.env.Code, rec.body)
			}
			if a.Admin {
				rec = env.do(t, "GET", a.Name, "", "", env.userToken)
				if rec.status != http.StatusForbidden || rec.env.Code != 403 {
					t.Errorf("%s as normal user: status %d code %d body %s", a.Name, rec.status, rec.env.Code, rec.body)
				}
			}
		}
	})

	t.Run("required_params", func(t *testing.T) {
		names := make([]string, 0, len(liveRequired))
		for name := range liveRequired {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			a := env.reg.Get(name)
			token := env.userToken
			if a.Admin {
				token = env.adminToken
			}
			rec := env.do(t, "GET", name, "", "", token)
			if rec.status < 400 || rec.status >= 500 {
				t.Errorf("%s with no %s: status %d body %s", name, strings.Join(liveRequired[name], ","), rec.status, rec.body)
				continue
			}
			if rec.env.Code == 0 || rec.env.Msg == "" {
				t.Errorf("%s with missing params: code %d msg %q", name, rec.env.Code, rec.env.Msg)
			}
		}
	})

	t.Run("all_actions_requested", func(t *testing.T) {
		var missing []string
		for _, a := range actions {
			if _, ok := liveRequested.Load(a.Name); !ok {
				missing = append(missing, a.Name)
			}
		}
		if len(missing) > 0 {
			t.Fatalf("%d actions never requested: %v", len(missing), missing)
		}
		if got := liveRequests.Load(); got < int64(len(actions)) {
			t.Fatalf("only %d requests for %d actions", got, len(actions))
		}
	})

	t.Run("success_coverage", func(t *testing.T) {
		var missing []string
		for _, a := range actions {
			if _, ok := liveSucceeded.Load(a.Name); ok || liveSuccessAllowed[a.Name] {
				continue
			}
			missing = append(missing, a.Name)
		}
		if len(missing) > 0 {
			t.Fatalf("%d actions have no successful request: %v", len(missing), missing)
		}
	})

	t.Logf("live run: %d requests, %d/%d actions requested, %d succeeded, %d allowed external-only",
		liveRequests.Load(), countMap(&liveRequested), len(actions), countMap(&liveSucceeded), len(liveSuccessAllowed))
}

func countMap(m interface{ Range(func(any, any) bool) }) int {
	n := 0
	m.Range(func(any, any) bool { n++; return true })
	return n
}

var _ = fmt.Sprintf
