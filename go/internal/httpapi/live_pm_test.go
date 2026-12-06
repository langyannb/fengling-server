package httpapi_test

// Private messages over the real store. Fixture conversations: conv 1 = alice
// and bob, conv 2 = alice and carol.

import (
	"net/http"
	"testing"
)

func TestLivePM(t *testing.T) {
	env := openLiveEnv(t)

	t.Run("pm_conversations", func(t *testing.T) {
		var d struct {
			List []struct {
				ConvID   int64  `json:"conv_id"`
				LastTime string `json:"last_time"`
				Unread   int64  `json:"unread"`
			} `json:"list"`
			TotalUnread int64 `json:"total_unread"`
		}
		dataAs(t, "pm_conversations", env.do(t, "GET", "pm_conversations", "", "", env.userToken).
			expectOK(t, "pm_conversations"), &d)
		if len(d.List) != 2 || d.List[0].ConvID == 0 || d.TotalUnread == 0 {
			t.Fatalf("conversations: %+v", d)
		}
		for _, c := range d.List {
			if c.LastTime == "" {
				t.Fatalf("last_time empty: %+v", c)
			}
		}
		env.do(t, "GET", "pm_conversations", "", "", "").expectErr(t, "pm_conversations", http.StatusUnauthorized, 401)
	})

	t.Run("pm_messages", func(t *testing.T) {
		var d struct {
			ConvID int64 `json:"conv_id"`
			List   []struct {
				ID      int64  `json:"id"`
				Content string `json:"content"`
			} `json:"list"`
		}
		dataAs(t, "pm_messages", env.do(t, "GET", "pm_messages", "conv_id=1&limit=10", "", env.userToken).
			expectOK(t, "pm_messages"), &d)
		if d.ConvID != 1 || len(d.List) != 3 || d.List[2].ID != 3 {
			t.Fatalf("pm_messages: %+v", d)
		}
		env.do(t, "GET", "pm_messages", "conv_id=999", "", env.userToken).
			expectErr(t, "pm_messages", http.StatusBadRequest, 1)
	})

	t.Run("pm_read", func(t *testing.T) {
		var d struct {
			LastReadID int64 `json:"last_read_id"`
		}
		dataAs(t, "pm_read", env.do(t, "POST", "pm_read", "", `{"conv_id":1,"last_id":2}`, env.userToken).
			expectOK(t, "pm_read"), &d)
		if d.LastReadID != 2 {
			t.Fatalf("pm_read: %+v", d)
		}
		if got := mustScalarInt(t, env.db, "SELECT last_read_id FROM social_pm_reads WHERE user_id=2 AND conv_id=1"); got != 2 {
			t.Fatalf("social_pm_reads.last_read_id = %d", got)
		}
	})

	t.Run("pm_send", func(t *testing.T) {
		var d struct {
			ID        int64  `json:"id"`
			ConvID    int64  `json:"conv_id"`
			CreatedAt string `json:"created_at"`
		}
		dataAs(t, "pm_send", env.do(t, "POST", "pm_send", "", `{"to_user":3,"content":"live pm"}`, env.userToken).
			expectOK(t, "pm_send"), &d)
		if d.ID == 0 || d.ConvID != 1 || d.CreatedAt == "" {
			t.Fatalf("pm_send: %+v", d)
		}
		if got := mustScalarInt(t, env.db, "SELECT last_message_id FROM social_pms WHERE id=1"); got != d.ID {
			t.Fatalf("social_pms.last_message_id = %d, want %d", got, d.ID)
		}
		env.do(t, "POST", "pm_send", "", `{"to_user":3,"content":""}`, env.userToken).
			expectErr(t, "pm_send", http.StatusBadRequest, 1)
		// Recall the message just created, so the 5-minute rule is satisfied.
		env.do(t, "POST", "pm_recall", "", `{"id":`+itoa(d.ID)+`}`, env.userToken).expectOK(t, "pm_recall")
		if got := mustScalarInt(t, env.db, "SELECT is_recalled FROM social_pm_messages WHERE id=?", d.ID); got != 1 {
			t.Fatalf("pm message recalled = %d", got)
		}
	})
}
