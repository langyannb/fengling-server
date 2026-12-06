package httpapi_test

// Group chat actions over the real store. Message ids and memberships match the
// shared fixture: group 1 has admin/alice/bob, group 2 has alice only.

import (
	"net/http"
	"testing"
)

func TestLiveSocial(t *testing.T) {
	env := openLiveEnv(t)

	t.Run("social_groups", func(t *testing.T) {
		var guest struct {
			List []struct {
				ID          int64 `json:"id"`
				MemberCount int64 `json:"member_count"`
				IsMember    int64 `json:"is_member"`
				Unread      int64 `json:"unread"`
			} `json:"list"`
		}
		dataAs(t, "social_groups", env.do(t, "GET", "social_groups", "", "", "").expectOK(t, "social_groups"), &guest)
		if len(guest.List) != 2 || guest.List[0].IsMember != 0 {
			t.Fatalf("guest groups: %+v", guest)
		}
		var mine struct {
			List []struct {
				ID       int64 `json:"id"`
				IsMember int64 `json:"is_member"`
				Unread   int64 `json:"unread"`
			} `json:"list"`
		}
		dataAs(t, "social_groups", env.do(t, "GET", "social_groups", "", "", env.userToken).expectOK(t, "social_groups member"),
			&mine)
		if len(mine.List) != 2 || mine.List[0].IsMember != 1 || mine.List[0].Unread == 0 {
			t.Fatalf("member groups: %+v", mine)
		}
	})

	t.Run("social_group", func(t *testing.T) {
		var d struct {
			Group struct {
				ID          int64 `json:"id"`
				MemberCount int64 `json:"member_count"`
			} `json:"group"`
			Admins []map[string]any `json:"admins"`
		}
		dataAs(t, "social_group", env.do(t, "GET", "social_group", "id=1", "", "").expectOK(t, "social_group"), &d)
		if d.Group.ID != 1 || d.Group.MemberCount != 3 || len(d.Admins) == 0 {
			t.Fatalf("social_group: %+v", d)
		}
	})

	t.Run("social_group_members", func(t *testing.T) {
		var d struct {
			List []struct {
				ID       int64  `json:"id"`
				Role     string `json:"role"`
				Nickname string `json:"nickname"`
			} `json:"list"`
			Total    int   `json:"total"`
			IsMember int64 `json:"is_member"`
		}
		dataAs(t, "social_group_members", env.do(t, "GET", "social_group_members", "group_id=1", "", env.userToken).
			expectOK(t, "social_group_members"), &d)
		if d.Total != 3 || d.List[0].Role != "owner" || d.List[0].ID != 1 || d.IsMember != 1 {
			t.Fatalf("members: %+v", d)
		}
	})

	t.Run("social_group_images", func(t *testing.T) {
		var d struct {
			List  []map[string]any `json:"list"`
			Total int              `json:"total"`
		}
		dataAs(t, "social_group_images", env.do(t, "GET", "social_group_images", "group_id=1", "", "").
			expectOK(t, "social_group_images"), &d)
		if d.Total != 1 || len(d.List) != 1 || d.List[0]["image"] != "x.png" {
			t.Fatalf("gallery: %+v", d)
		}
	})

	t.Run("social_messages", func(t *testing.T) {
		var d struct {
			List []struct {
				ID        int64  `json:"id"`
				CreatedAt string `json:"created_at"`
			} `json:"list"`
			HasMore bool  `json:"has_more"`
			MyID    int64 `json:"my_id"`
		}
		dataAs(t, "social_messages", env.do(t, "GET", "social_messages", "group_id=1&limit=4", "", env.userToken).
			expectOK(t, "social_messages"), &d)
		if len(d.List) != 4 || d.List[0].ID != 5 || !d.HasMore || d.MyID != 2 {
			t.Fatalf("messages: %+v", d)
		}
		if d.List[0].CreatedAt == "" {
			t.Fatal("message created_at empty")
		}
		// A huge page_size is clamped by the handler and stays a 200.
		dataAs(t, "social_messages clamp", env.do(t, "GET", "social_messages", "group_id=1&limit=9999", "", env.userToken).
			expectOK(t, "social_messages clamp"), &d)
		if len(d.List) > 100 {
			t.Fatalf("limit clamp returned %d rows", len(d.List))
		}
	})

	t.Run("social_read_and_mute", func(t *testing.T) {
		var read struct {
			LastReadID int64 `json:"last_read_id"`
		}
		dataAs(t, "social_read", env.do(t, "POST", "social_read", "", `{"group_id":1,"last_id":5}`, env.userToken).
			expectOK(t, "social_read"), &read)
		if read.LastReadID != 5 {
			t.Fatalf("social_read: %+v", read)
		}
		var mute struct {
			Muted int `json:"muted"`
		}
		dataAs(t, "social_mute_set", env.do(t, "POST", "social_mute_set", "", `{"group_id":2,"muted":1}`, env.userToken).
			expectOK(t, "social_mute_set"), &mute)
		if mute.Muted != 1 {
			t.Fatalf("social_mute_set: %+v", mute)
		}
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_mutes WHERE group_id=2 AND user_id=2"); got != 1 {
			t.Fatalf("social_mutes rows = %d", got)
		}
	})

	t.Run("social_group_join_and_leave", func(t *testing.T) {
		env.do(t, "POST", "social_group_join", "", `{"group_id":2}`, env.adminToken).expectOK(t, "social_group_join")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_group_members WHERE group_id=2 AND user_id=1"); got != 1 {
			t.Fatalf("joined member rows = %d", got)
		}
		env.do(t, "POST", "social_group_leave", "", `{"group_id":2}`, env.adminToken).expectOK(t, "social_group_leave")
		if got := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_group_members WHERE group_id=2 AND user_id=1"); got != 0 {
			t.Fatalf("member rows after leave = %d", got)
		}
	})

	t.Run("social_send_and_recall", func(t *testing.T) {
		var sent struct {
			ID        int64  `json:"id"`
			CreatedAt string `json:"created_at"`
		}
		dataAs(t, "social_send", env.do(t, "POST", "social_send", "", `{"group_id":1,"content":"live hello"}`, env.adminToken).
			expectOK(t, "social_send"), &sent)
		if sent.ID == 0 || sent.CreatedAt == "" {
			t.Fatalf("social_send: %+v", sent)
		}
		if n := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM social_messages WHERE content='live hello'"); n != 1 {
			t.Fatalf("sent message rows = %d", n)
		}
		env.do(t, "POST", "social_recall", "", `{"id":1}`, env.adminToken).expectOK(t, "social_recall")
		if got := mustScalarInt(t, env.db, "SELECT is_recalled FROM social_messages WHERE id=1"); got != 1 {
			t.Fatalf("message 1 recalled = %d", got)
		}
	})

	t.Run("social_group_notice_and_allmute", func(t *testing.T) {
		env.do(t, "POST", "social_group_notice_set", "", `{"group_id":1,"notice":"live notice"}`, env.adminToken).
			expectOK(t, "social_group_notice_set")
		if got := mustScalarString(t, env.db, "SELECT notice FROM social_groups WHERE id=1"); got != "live notice" {
			t.Fatalf("notice = %q", got)
		}
		env.do(t, "POST", "social_group_allmute_set", "", `{"group_id":1,"muted":1}`, env.adminToken).
			expectOK(t, "social_group_allmute_set")
		if got := mustScalarInt(t, env.db, "SELECT all_muted FROM social_groups WHERE id=1"); got != 1 {
			t.Fatalf("all_muted = %d", got)
		}
		env.do(t, "POST", "social_group_allmute_set", "", `{"group_id":1,"muted":0}`, env.adminToken).
			expectOK(t, "social_group_allmute_set")
	})

	t.Run("admin_user_mute", func(t *testing.T) {
		var d struct {
			UserID  int64  `json:"user_id"`
			UntilAt string `json:"until_at"`
			Reason  string `json:"reason"`
		}
		dataAs(t, "admin_user_mute", env.do(t, "POST", "admin_user_mute", "",
			`{"user_id":3,"group_id":1,"minutes":60,"reason":"spam"}`, env.adminToken).
			expectOK(t, "admin_user_mute"), &d)
		if d.UserID != 3 || d.UntilAt == "" || d.Reason != "spam" {
			t.Fatalf("admin_user_mute: %+v", d)
		}
		env.do(t, "POST", "admin_user_unmute", "", `{"user_id":3}`, env.adminToken).expectOK(t, "admin_user_unmute")
	})

	// Error mapping: missing token is 401, the handler still validates input.
	t.Run("social_errors", func(t *testing.T) {
		env.do(t, "GET", "social_messages", "group_id=1", "", "").expectErr(t, "social_messages", http.StatusUnauthorized, 401)
		env.do(t, "POST", "social_send", "", `{"group_id":1,"content":""}`, env.adminToken).
			expectErr(t, "social_send", http.StatusBadRequest, 1)
		env.do(t, "GET", "social_group", "id=999", "", "").expectErr(t, "social_group", http.StatusBadRequest, 1)
	})
}
