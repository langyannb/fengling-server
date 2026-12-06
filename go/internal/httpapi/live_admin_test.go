package httpapi_test

// Admin group/message/notification/PM/tag actions over the real store.

import (
	"net/http"
	"testing"
)

func TestLiveAdmin(t *testing.T) {
	env := openLiveEnv(t)

	t.Run("admin_groups", func(t *testing.T) {
		var d struct {
			List []struct {
				ID           int64 `json:"id"`
				MemberCount  int64 `json:"member_count"`
				MessageCount int64 `json:"message_count"`
			} `json:"list"`
		}
		dataAs(t, "admin_groups", env.do(t, "GET", "admin_groups", "", "", env.adminToken).
			expectOK(t, "admin_groups"), &d)
		if len(d.List) != 2 || d.List[0].MemberCount == 0 {
			t.Fatalf("admin_groups: %+v", d)
		}
	})

	var liveGroupID int64
	t.Run("admin_group_save", func(t *testing.T) {
		env.do(t, "POST", "admin_group_save", "", `{"id":1,"name":"Renamed","icon":"","sort_order":9}`, env.adminToken).
			expectOK(t, "admin_group_save")
		if got := mustScalarString(t, env.db, "SELECT name FROM social_groups WHERE id=1"); got != "Renamed" {
			t.Fatalf("social_groups.name = %q", got)
		}
		var created struct{ ID int64 }
		dataAs(t, "admin_group_save", env.do(t, "POST", "admin_group_save", "", `{"name":"LiveGroup"}`, env.adminToken).
			expectOK(t, "admin_group_save"), &created)
		if created.ID == 0 {
			t.Fatal("new group id 0")
		}
		liveGroupID = created.ID
	})

	t.Run("admin_group_members", func(t *testing.T) {
		var d struct {
			List []struct {
				ID      int64  `json:"id"`
				Role    string `json:"role"`
				IsAdmin int64  `json:"is_admin"`
			} `json:"list"`
			Total int `json:"total"`
		}
		dataAs(t, "admin_group_members", env.do(t, "GET", "admin_group_members", "group_id=1", "", env.adminToken).
			expectOK(t, "admin_group_members"), &d)
		if d.Total != 3 || d.List[0].ID != 1 || d.List[0].Role != "owner" || d.List[0].IsAdmin != 1 {
			t.Fatalf("admin_group_members: %+v", d)
		}
	})

	t.Run("admin_group_member_remove", func(t *testing.T) {
		env.do(t, "POST", "admin_group_member_remove", "", `{"group_id":1,"user_id":3}`, env.adminToken).
			expectOK(t, "admin_group_member_remove")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_group_members WHERE group_id=1 AND user_id=3"); got != 0 {
			t.Fatalf("member rows = %d", got)
		}
	})

	t.Run("admin_group_delete", func(t *testing.T) {
		env.do(t, "POST", "admin_group_delete", "", `{"id":`+itoa(liveGroupID)+`}`, env.adminToken).
			expectOK(t, "admin_group_delete")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_groups WHERE id=?", liveGroupID); got != 0 {
			t.Fatalf("group survived delete")
		}
	})

	t.Run("admin_social_messages", func(t *testing.T) {
		var d struct {
			List []struct {
				GroupName string `json:"group_name"`
				Nickname  string `json:"nickname"`
				Content   string `json:"content"`
			} `json:"list"`
			Total int `json:"total"`
		}
		dataAs(t, "admin_social_messages", env.do(t, "GET", "admin_social_messages", "group_id=1&keyword=m", "", env.adminToken).
			expectOK(t, "admin_social_messages"), &d)
		if d.Total < 6 || d.List[0].GroupName == "" || d.List[0].Nickname == "" {
			t.Fatalf("admin_social_messages: %+v", d)
		}
	})

	t.Run("admin_social_message_delete_and_clear", func(t *testing.T) {
		env.do(t, "POST", "admin_social_message_delete", "", `{"id":2}`, env.adminToken).
			expectOK(t, "admin_social_message_delete")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_messages WHERE id=2"); got != 0 {
			t.Fatalf("message 2 survived delete")
		}
		env.do(t, "POST", "admin_social_message_clear", "", `{"group_id":2}`, env.adminToken).
			expectOK(t, "admin_social_message_clear")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_messages WHERE group_id=2"); got != 0 {
			t.Fatalf("group 2 messages left = %d", got)
		}
	})

	t.Run("admin_notification_list_and_send", func(t *testing.T) {
		var d struct {
			List []struct {
				UserName string  `json:"user_name"`
				Nickname *string `json:"nickname"`
			} `json:"list"`
			Total int `json:"total"`
		}
		dataAs(t, "admin_notification_list", env.do(t, "GET", "admin_notification_list", "", "", env.adminToken).
			expectOK(t, "admin_notification_list"), &d)
		if d.Total != 4 || d.List[0].UserName == "" {
			t.Fatalf("admin_notification_list: %+v", d)
		}
		var sent struct {
			Count int `json:"count"`
		}
		dataAs(t, "admin_notify_send", env.do(t, "POST", "admin_notify_send", "",
			`{"title":"all","content":"body","link":"x","type":"system"}`, env.adminToken).
			expectOK(t, "admin_notify_send"), &sent)
		if sent.Count != 4 {
			t.Fatalf("broadcast count = %d", sent.Count)
		}
		if n := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM notifications WHERE title='all'"); n != 4 {
			t.Fatalf("broadcast rows = %d", n)
		}
	})

	t.Run("admin_notification_delete", func(t *testing.T) {
		env.do(t, "POST", "admin_notification_delete", "", `{"id":3}`, env.adminToken).
			expectOK(t, "admin_notification_delete")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM notifications WHERE id=3"); got != 0 {
			t.Fatalf("notification 3 survived")
		}
	})

	t.Run("admin_pm", func(t *testing.T) {
		var convs struct {
			List []struct {
				ID           int64  `json:"id"`
				MessageCount int64  `json:"message_count"`
				LastContent  string `json:"last_content"`
			} `json:"list"`
			Total int `json:"total"`
		}
		dataAs(t, "admin_pm_conversations", env.do(t, "GET", "admin_pm_conversations", "", "", env.adminToken).
			expectOK(t, "admin_pm_conversations"), &convs)
		if convs.Total != 2 || convs.List[0].MessageCount == 0 {
			t.Fatalf("admin_pm_conversations: %+v", convs)
		}
		var msgs struct {
			List []struct {
				FromName string `json:"from_name"`
				ToName   string `json:"to_name"`
				Content  string `json:"content"`
			} `json:"list"`
			Total int `json:"total"`
		}
		dataAs(t, "admin_pm_messages", env.do(t, "GET", "admin_pm_messages", "conv_id=1", "", env.adminToken).
			expectOK(t, "admin_pm_messages"), &msgs)
		if msgs.Total != 3 || msgs.List[0].FromName == "" || msgs.List[0].ToName == "" {
			t.Fatalf("admin_pm_messages: %+v", msgs)
		}
		env.do(t, "POST", "admin_pm_message_delete", "", `{"id":2}`, env.adminToken).
			expectOK(t, "admin_pm_message_delete")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_pm_messages WHERE id=2"); got != 0 {
			t.Fatalf("pm message 2 survived")
		}
		env.do(t, "POST", "admin_pm_clear", "", `{"conv_id":1}`, env.adminToken).expectOK(t, "admin_pm_clear")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_pm_messages WHERE conv_id=1"); got != 0 {
			t.Fatalf("conv 1 messages left = %d", got)
		}
	})

	t.Run("admin_tags", func(t *testing.T) {
		var d struct {
			Presets []string `json:"presets"`
			Used    []string `json:"used"`
		}
		var set struct {
			Tags []string `json:"tags"`
		}
		dataAs(t, "admin_user_tags_set", env.do(t, "POST", "admin_user_tags_set", "",
			`{"user_id":2,"tags":"a，b、a，123456789012，c，d，e，f"}`, env.adminToken).
			expectOK(t, "admin_user_tags_set"), &set)
		if len(set.Tags) != 5 || set.Tags[0] != "a" || set.Tags[4] != "e" {
			t.Fatalf("normalized tags: %+v", set)
		}
		dataAs(t, "admin_tags", env.do(t, "GET", "admin_tags", "", "", env.adminToken).
			expectOK(t, "admin_tags"), &d)
		if len(d.Used) < 5 || len(d.Presets) == 0 {
			t.Fatalf("admin_tags: %+v", d)
		}
		before := len(d.Presets)
		dataAs(t, "admin_tag_preset_save", env.do(t, "POST", "admin_tag_preset_save", "", `{"tag":"新标签"}`, env.adminToken).
			expectOK(t, "admin_tag_preset_save"), &d)
		if len(d.Presets) != before+1 || d.Presets[len(d.Presets)-1] != "新标签" {
			t.Fatalf("preset save: %+v", d)
		}
		env.do(t, "POST", "admin_tag_preset_delete", "", `{"tag":"新标签"}`, env.adminToken).
			expectOK(t, "admin_tag_preset_delete")
		dataAs(t, "admin_tags", env.do(t, "GET", "admin_tags", "", "", env.adminToken).
			expectOK(t, "admin_tags"), &d)
		if len(d.Presets) != before {
			t.Fatalf("preset delete: %+v", d)
		}
	})

	t.Run("admin_errors", func(t *testing.T) {
		env.do(t, "GET", "admin_groups", "", "", env.userToken).expectErr(t, "admin_groups", http.StatusForbidden, 403)
		env.do(t, "GET", "admin_groups", "", "", "").expectErr(t, "admin_groups", http.StatusUnauthorized, 401)
		env.do(t, "POST", "admin_group_delete", "", `{}`, env.adminToken).
			expectErr(t, "admin_group_delete", http.StatusBadRequest, 1)
	})
}
