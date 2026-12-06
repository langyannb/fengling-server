package store

// Semantic checks on real MySQL. Each fixture list is deterministic so the
// assertions describe behaviour, not just "the SQL parsed".

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

func seedFixtures(t *testing.T, db *sql.DB) {
	t.Helper()
	stmts := []string{
		`INSERT INTO users (id, username, password, nickname, email, email_verified, role, is_active, tags) VALUES
		  (1,'admin','x','Admin','admin@example.com',1,'admin',1,'官方'),
		  (2,'alice','x','Alice','alice@example.com',1,'user',1,''),
		  (3,'bob','x','','bob@example.com',1,'user',1,''),
		  (4,'carol','x','Carol','carol@example.com',1,'user',1,'')`,
		`INSERT INTO sessions (user_id, token) VALUES (1,'s-admin'),(2,'s-alice')`,
		`INSERT INTO categories (id,parent_id,name,color,icon,sort_order) VALUES
		  (1,0,'top','#111','',1),(2,1,'child','#222','',2),(3,0,'other','#333','',3)`,
		`INSERT INTO apps (id,category_id,name,icon,version,description,screenshots,contributor_qq,
		    package_name,download_count,rating,sort_order,pack_id,is_top,is_featured,is_active,
		    release_date,new_until)
		  VALUES
		  (1,2,'AppOne','i1','1.0','d1','["a.png"]','1001','p1',10,4.5,1,NULL,1,0,1,CURDATE(),DATE_ADD(NOW(), INTERVAL 1 DAY)),
		  (2,1,'AppTwo','i2','2.0','d2',NULL,'','p2',5,4.0,2,1,0,1,1,DATE_SUB(CURDATE(), INTERVAL 1 DAY),NULL),
		  (3,1,'PackChild','i3','3.0','d3',NULL,'','p3',0,0.0,3,1,0,0,1,CURDATE(),NULL),
		  (4,2,'Inactive','i4','4.0','d4',NULL,'','p4',0,0.0,4,NULL,0,0,0,NULL,NULL),
		  (5,NULL,'NoCategory','i5','5.0','d5',NULL,'','p5',0,0.0,5,NULL,0,0,1,NULL,NULL)`,
		`INSERT INTO pan_links (id,app_id,pan_type,label,url,password,sort_order,is_active) VALUES
		  (1,1,'uc','second','u1','',2,1),
		  (2,1,'uc','first','u2','',1,1),
		  (3,2,'uc','off','u3','',1,0)`,
		`INSERT INTO clicks (link_id,ip,user_agent,referer,created_at) VALUES
		  (1,'1.1.1.1','ua','r',NOW()),
		  (1,'1.1.1.2','ua','r',NOW()),
		  (2,'1.1.1.3','ua','r',DATE_SUB(NOW(), INTERVAL 2 DAY))`,
		`INSERT INTO banners (id,image,title,app_id,url,sort_order,is_active) VALUES
		  (1,'b.png','b',1,'u',1,1),(2,'b2.png','b2',NULL,'u',2,0)`,
		`INSERT INTO contributors (id,qq,name,bio,sort_order) VALUES (1,'1001','C','bio',1)`,
		`INSERT INTO social_groups (id,name,icon,description,notice,sort_order,is_active,all_muted) VALUES
		  (1,'group-1','i','d','n',1,1,0),(2,'group-2','i2','d2','n2',2,1,1)`,
		`INSERT INTO social_group_members (id,group_id,user_id,role,joined_at) VALUES
		  (1,1,1,'owner',NOW()),(2,1,2,'member',NOW()),(3,1,3,'admin',NOW()),(4,2,2,'member',NOW())`,
		`INSERT INTO social_messages
		  (id,group_id,user_id,content,at_users,quote_id,image,image_w,image_h,video,video_w,video_h,
		   video_duration,video_size,msg_type,is_recalled,created_at)
		  VALUES
		  (1,1,1,'m1','',0,'',0,0,'',0,0,0,0,'',0,NOW()),
		  (2,1,2,'m2','0',0,'',0,0,'',0,0,0,0,'',0,NOW()),
		  (3,1,3,'m3','2',0,'',0,0,'',0,0,0,0,'',0,NOW()),
		  (4,1,2,'m4','',0,'x.png',10,20,'',0,0,0,0,'',0,NOW()),
		  (5,1,1,'m5','',0,'',0,0,'v.mp4',1,2,3,4,'video',0,NOW()),
		  (6,1,2,'system','',0,'',0,0,'',0,0,0,0,'system',0,NOW()),
		  (7,1,1,'recalled','',0,'',0,0,'',0,0,0,0,'',1,NOW()),
		  (8,1,3,'m8','',4,'',0,0,'',0,0,0,0,'',0,NOW()),
		  (9,2,2,'g2m1','',0,'',0,0,'',0,0,0,0,'',0,NOW())`,
		`INSERT INTO social_reads (user_id,group_id,last_read_id,updated_at) VALUES (1,1,0,NOW()),(2,1,2,NOW())`,
		`INSERT INTO social_mutes (group_id,user_id,created_at) VALUES (1,2,NOW()),(2,2,NOW())`,
		`INSERT INTO social_user_mutes (group_id,user_id,until_at,reason,created_by) VALUES
		  (0,1,NULL,'site',1),
		  (1,2,DATE_ADD(NOW(), INTERVAL 1 DAY),'temp',1),
		  (1,3,DATE_SUB(NOW(), INTERVAL 1 DAY),'gone',1)`,
		`INSERT INTO notifications (id,user_id,title,content,type,link,is_read,created_at) VALUES
		  (1,1,'n1','c1','system','',0,NOW()),
		  (2,1,'n2','c2','lottery','',0,NOW()),
		  (3,1,'n3','c3','system','',1,NOW()),
		  (4,2,'n4','c4','system','',1,NOW())`,
		`INSERT INTO crash_reports (device,android_version,app_version,stack,ip) VALUES
		  ('d1','14','1','s','1.1.1.1'),('d2','13','2','s','1.1.1.2')`,
		`INSERT INTO harm_reports (app_id,app_name,content,contact,status,ip) VALUES
		  (1,'AppOne','bad','q',0,'1.1.1.1'),(2,'AppTwo','bad2','q',1,'1.1.1.2')`,
		`INSERT INTO social_pms (id,user_a,user_b,last_message_id,last_at,created_at) VALUES
		  (1,2,3,3,NOW(),NOW()),(2,2,4,4,NOW(),NOW())`,
		`INSERT INTO social_pm_messages
		  (id,conv_id,from_user,to_user,content,image,image_w,image_h,video,msg_type,is_recalled,created_at)
		  VALUES
		  (1,1,2,3,'pm1','',0,0,'','',0,NOW()),
		  (2,1,2,3,'pm2','',0,0,'','',0,NOW()),
		  (3,1,3,2,'pm3','',0,0,'','',0,NOW()),
		  (4,2,2,4,'pm4','',0,0,'','',0,NOW())`,
		`INSERT INTO social_pm_reads (user_id,conv_id,last_read_id,updated_at) VALUES (3,1,1,NOW())`,
		`INSERT INTO ws_client_msgs (user_id,client_msg_id,msg_id,conv_id,group_id) VALUES
		  (1,'gc1',1,0,1),(2,'pc1',1,1,0),(2,'gc2',9,0,2)`,
		`INSERT INTO lottery_prizes (id,name,card_type,description,sort_order,is_active,weight) VALUES
		  (1,'p1','天卡','d1',1,1,100),(2,'p2','周卡','d2',2,1,50),(3,'p3','月卡','d3',3,0,10)`,
		`INSERT INTO lottery_codes (id,prize_id,code,user_id,used_at) VALUES
		  (1,1,'c1',0,NULL),(2,1,'c2',0,NULL),(3,1,'c3',3,NOW()),(4,2,'c4',0,NULL)`,
		`INSERT INTO lottery_draws (id,user_id,prize_id,code_id,code,created_at) VALUES
		  (1,3,1,3,'c3',NOW())`,
		`INSERT INTO player_cache (qiu_id,username,avatar,rank_no,rank_text,level,max_level,record_json,raw_json)
		  VALUES ('q1','Player','a.png',7,'rank7','L1','L2','{}','{}')`,
	}
	for _, s := range stmts {
		mustExec(t, db, s)
	}
}

func count(t *testing.T, db *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
	return n
}

func TestMySQLFixtureSemantics(t *testing.T) {
	m := openLiveDB(t)
	db := m.db
	resetLiveSchema(t, db)
	seedFixtures(t, db)
	ctx := context.Background()

	t.Run("pagination_and_around", func(t *testing.T) {
		rows, err := m.ListMessages(ctx, MessageQuery{GroupID: 1, Limit: 3})
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 3 || rows[0].ID != 6 || rows[2].ID != 8 {
			t.Fatalf("latest page ids = %v, want [6 7 8]", messageIDs(rows))
		}
		rows, err = m.ListMessages(ctx, MessageQuery{GroupID: 1, BeforeID: 6, Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		if got := messageIDs(rows); fmt.Sprint(got) != "[4 5]" {
			t.Fatalf("before page = %v, want [4 5]", got)
		}
		rows, err = m.ListMessages(ctx, MessageQuery{GroupID: 1, AfterID: 6, Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		if got := messageIDs(rows); fmt.Sprint(got) != "[7 8]" {
			t.Fatalf("after page = %v, want [7 8]", got)
		}
		rows, err = m.ListMessages(ctx, MessageQuery{GroupID: 1, AroundID: 4, Limit: 6})
		if err != nil {
			t.Fatal(err)
		}
		// CONTRACT-NOTES: social around_id takes half = max(5, limit/2) on each
		// side, so the result may be larger than limit.
		if got := messageIDs(rows); fmt.Sprint(got) != "[1 2 3 4 5 6 7 8]" {
			t.Fatalf("around = %v, want [1..8]", got)
		}
		if n, err := m.CountMessagesBefore(ctx, 1, 5); err != nil || n != 4 {
			t.Fatalf("CountMessagesBefore = %d %v, want 4", n, err)
		}

		quotes, err := m.QuoteMessages(ctx, []int64{3})
		if err != nil {
			t.Fatal(err)
		}
		if q := quotes[3]; q.Nickname != "用户3" {
			t.Fatalf("quote nickname fallback = %q, want 用户3", q.Nickname)
		}
		pm, err := m.ListPMMessages(ctx, PMMessageQuery{ConvID: 1, Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		if len(pm) != 2 || pm[0].ID != 2 || pm[1].ID != 3 {
			t.Fatalf("pm latest = %+v", pm)
		}
		pm, err = m.ListPMMessages(ctx, PMMessageQuery{ConvID: 1, AroundID: 2, Limit: 4})
		if err != nil {
			t.Fatal(err)
		}
		if len(pm) != 2 || pm[0].ID != 1 || pm[1].ID != 2 {
			t.Fatalf("pm around = %+v", pm)
		}
	})

	t.Run("unread_mentions_and_last", func(t *testing.T) {
		unread, err := m.UnreadMap(ctx, 2)
		if err != nil {
			t.Fatal(err)
		}
		if u := unread[1]; u.Count != 3 || u.FirstID != 3 {
			t.Fatalf("unread alice g1 = %+v, want {3 3}", u)
		}
		mentions, err := m.MentionMap(ctx, 2)
		if err != nil {
			t.Fatal(err)
		}
		if mt := mentions[1]; mt.AtMe != 1 || mt.AtMeFirst != 3 || mt.AtAll != 0 {
			t.Fatalf("mention alice g1 = %+v", mt)
		}
		mentions, err = m.MentionMap(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if mt := mentions[1]; mt.AtAll != 1 || mt.AtAllFirst != 2 {
			t.Fatalf("mention admin g1 = %+v", mt)
		}
		last, err := m.LastMessages(ctx, []int64{1, 2})
		if err != nil {
			t.Fatal(err)
		}
		if last[1] == nil || last[1].ID != 8 || last[2] == nil || last[2].ID != 9 {
			t.Fatalf("last messages = %+v", last)
		}
		pmUnread, err := m.PMUnreadMap(ctx, 3)
		if err != nil {
			t.Fatal(err)
		}
		if u := pmUnread[1]; u.Count != 1 || u.FirstID != 2 {
			t.Fatalf("pm unread bob conv1 = %+v", u)
		}
	})

	t.Run("notifications", func(t *testing.T) {
		rows, total, unread, byType, err := m.ListNotifications(ctx, 1, false, 0, 2)
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 2 || rows[0].ID != 3 || total != 3 || unread != 2 {
			t.Fatalf("list = %+v total=%d unread=%d", rows, total, unread)
		}
		if byType["system"] != 1 || byType["lottery"] != 1 {
			t.Fatalf("byType = %v", byType)
		}
		rows, total, _, _, err = m.ListNotifications(ctx, 1, true, 0, 10)
		if err != nil || total != 2 || len(rows) != 2 {
			t.Fatalf("unread only = %+v total=%d err=%v", rows, total, err)
		}
		if err := m.MarkNotificationsRead(ctx, 1, 2, false); err != nil {
			t.Fatal(err)
		}
		if _, _, unread, _, err := m.ListNotifications(ctx, 1, false, 0, 10); err != nil || unread != 1 {
			t.Fatalf("unread after mark = %d %v", unread, err)
		}
	})

	t.Run("admin_pagination", func(t *testing.T) {
		msgs, total, err := m.ListAdminMessages(ctx, 1, "m", 1, 2)
		if err != nil {
			t.Fatal(err)
		}
		if total != 7 || len(msgs) != 2 || msgs[0].ID <= msgs[1].ID {
			t.Fatalf("admin messages total=%d rows=%v", total, messageIDs(msgs))
		}
		users, total, err := m.ListAdminUsers(ctx, AdminUserFilter{Role: "user", Offset: 1, Limit: 2})
		if err != nil || total != 3 || len(users) != 2 {
			t.Fatalf("admin users total=%d len=%d err=%v", total, len(users), err)
		}
		codes, total, unused, used, err := m.ListAdminCodes(ctx, AdminCodeFilter{PrizeID: 1, Limit: 10})
		// unused/used are global counters in the PHP contract, not filtered by prize.
		if err != nil || total != 3 || unused != 3 || used != 1 {
			t.Fatalf("admin codes total=%d unused=%d used=%d err=%v", total, unused, used, err)
		}
		if len(codes) != 3 {
			t.Fatalf("admin codes rows=%d", len(codes))
		}
		draws, total, err := m.ListAdminDraws(ctx, 1, "", 0, 10)
		if err != nil || total != 1 || len(draws) != 1 {
			t.Fatalf("admin draws total=%d len=%d err=%v", total, len(draws), err)
		}
	})

	t.Run("idempotent_writes", func(t *testing.T) {
		if ok, err := m.JoinGroup(ctx, 1, 2, "member"); err != nil || ok {
			t.Fatalf("second JoinGroup ok=%v err=%v, want false", ok, err)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM social_group_members WHERE group_id=1 AND user_id=2"); n != 1 {
			t.Fatalf("duplicate member rows = %d", n)
		}
		c1, err := m.EnsureConversation(ctx, 2, 3)
		if err != nil || c1 != 1 {
			t.Fatalf("EnsureConversation = %d %v", c1, err)
		}
		if added, err := m.ImportCodes(ctx, 1, []string{"c1", "c2", "new"}); err != nil || added != 1 {
			t.Fatalf("ImportCodes dup added=%d err=%v, want 1 (only new)", added, err)
		}
		if err := m.SetSettingValue(ctx, "dup", "a"); err != nil {
			t.Fatal(err)
		}
		if err := m.SetSettingValue(ctx, "dup", "b"); err != nil {
			t.Fatal(err)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM settings WHERE `key`='dup'"); n != 1 {
			t.Fatalf("settings rows = %d", n)
		}
		if _, err := m.SetRead(ctx, 2, 1, 5); err != nil {
			t.Fatal(err)
		}
		if got, err := m.SetRead(ctx, 2, 1, 3); err != nil || got != 5 {
			t.Fatalf("SetRead lowered to %d err=%v", got, err)
		}
	})

	t.Run("utf8mb4_click_truncation", func(t *testing.T) {
		ua := strings.Repeat("a", 254) + "中"
		if _, err := m.ClickLink(ctx, 1, "127.0.0.1", ua, ua); err != nil {
			t.Fatalf("ClickLink multibyte: %v", err)
		}
		var chars int
		if err := db.QueryRow("SELECT CHAR_LENGTH(user_agent) FROM clicks WHERE ip='127.0.0.1' ORDER BY id DESC LIMIT 1").Scan(&chars); err != nil {
			t.Fatal(err)
		}
		if chars != 255 {
			t.Fatalf("stored user_agent chars = %d, want 255", chars)
		}
	})

	t.Run("lottery_transaction", func(t *testing.T) {
		pid, err := m.CreatePrize(ctx, LotteryPrizeInput{Name: "race", CardType: "d", SortOrder: 10, IsActive: 1, Weight: 100})
		if err != nil {
			t.Fatal(err)
		}
		codes := []string{"r1", "r2", "r3", "r4", "r5"}
		if added, err := m.ImportCodes(ctx, pid, codes); err != nil || added != 5 {
			t.Fatalf("race codes added=%d err=%v", added, err)
		}
		uid, err := m.CreateUser(ctx, NewUser{Username: "racer", PasswordHash: "x", Nickname: "R", IsActive: 1})
		if err != nil {
			t.Fatal(err)
		}
		if err := m.SetUserQuota(ctx, uid, 100); err != nil {
			t.Fatal(err)
		}
		// Keep the race on this prize only: DrawLottery picks from every active
		// prize with stock, so other fixtures would dilute the count.
		mustExec(t, db, "DELETE FROM lottery_codes WHERE prize_id <> ?", pid)
		mustExec(t, db, "UPDATE lottery_prizes SET is_active = 0 WHERE id <> ?", pid)
		req := LotteryDrawRequest{UserID: uid, DefaultPerUser: 100,
			DayStart: "2000-01-01 00:00:00", DayEnd: "2100-01-01 00:00:00",
			WeekStart: "2000-01-01 00:00:00", WeekEnd: "2100-01-01 00:00:00"}
		const workers = 20
		var (
			wg      sync.WaitGroup
			mu      sync.Mutex
			okCount int
			got     []string
		)
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				res, err := m.DrawLottery(ctx, req)
				if err == ErrLotteryNoStock || err != nil {
					return
				}
				mu.Lock()
				okCount++
				got = append(got, res.Code)
				mu.Unlock()
			}()
		}
		wg.Wait()
		if okCount != 5 {
			t.Fatalf("successful draws = %d, want 5 (codes=%v)", okCount, got)
		}
		seen := map[string]bool{}
		for _, c := range got {
			if seen[c] {
				t.Fatalf("duplicate code %s", c)
			}
			seen[c] = true
		}
		if n := count(t, db, "SELECT COUNT(*) FROM lottery_codes WHERE prize_id=? AND user_id>0", pid); n != 5 {
			t.Fatalf("used codes = %d, want 5", n)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM lottery_draws WHERE prize_id=?", pid); n != 5 {
			t.Fatalf("draw rows = %d, want 5", n)
		}
	})

	t.Run("content_branches", func(t *testing.T) {
		apps, err := m.ListApps(ctx, AppFilter{PackID: int64p(1), IncludeInactive: true})
		if err != nil || len(apps) != 2 {
			t.Fatalf("ListApps pack_id=1 len=%d err=%v", len(apps), err)
		}
		detail, err := m.GetAppDetail(ctx, 1, true)
		if err != nil || len(detail.PackItems) != 2 {
			t.Fatalf("GetAppDetail pack items = %+v err=%v", detail, err)
		}
		child, err := m.GetAppDetail(ctx, 2, true)
		if err != nil || child.ParentPack == nil || child.ParentPack.ID != 1 {
			t.Fatalf("GetAppDetail parent = %+v err=%v", child, err)
		}
		if _, err := m.ClickLink(ctx, 3, "1.1.1.1", "ua", "r"); err != ErrNotFound {
			t.Fatalf("ClickLink inactive err=%v, want ErrNotFound", err)
		}
		if n, err := m.CountHarmReports(ctx, "1.1.1.1", int64p(1), time.Now().Add(-time.Hour)); err != nil || n != 1 {
			t.Fatalf("CountHarmReports app filter = %d %v", n, err)
		}
		if n, err := m.ClearSocialMessages(ctx, nil, "m1"); err != nil || n != 2 {
			t.Fatalf("ClearSocialMessages keyword = %d %v", n, err)
		}
		if err := m.MergeNotification(ctx, 1, "merge", "a", "system", "l1"); err != nil {
			t.Fatal(err)
		}
		if err := m.MergeNotification(ctx, 1, "merge", "b", "system", "l2"); err != nil {
			t.Fatal(err)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM notifications WHERE user_id=1 AND title='merge'"); n != 1 {
			t.Fatalf("MergeNotification rows = %d, want 1", n)
		}
		if got, err := m.UserMuteState(ctx, 3, 1); err != nil || got != nil {
			t.Fatalf("expired mute state = %+v err=%v", got, err)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM social_user_mutes WHERE user_id=3 AND group_id=1"); n != 0 {
			t.Fatalf("expired mute row left = %d", n)
		}
	})

	t.Run("lottery_limits", func(t *testing.T) {
		if _, err := m.DeletePrize(ctx, 1); err != ErrPrizeHasDraws {
			t.Fatalf("DeletePrize with draws err=%v, want ErrPrizeHasDraws", err)
		}
		zero, err := m.CreateUser(ctx, NewUser{Username: "zero-quota", PasswordHash: "x", Nickname: "Z", IsActive: 1})
		if err != nil {
			t.Fatal(err)
		}
		if err := m.SetUserQuota(ctx, zero, 0); err != nil {
			t.Fatal(err)
		}
		base := LotteryDrawRequest{UserID: zero, DefaultPerUser: 0,
			DayStart: "2000-01-01 00:00:00", DayEnd: "2100-01-01 00:00:00",
			WeekStart: "2000-01-01 00:00:00", WeekEnd: "2100-01-01 00:00:00"}
		if _, err := m.DrawLottery(ctx, base); err == nil {
			t.Fatal("DrawLottery with quota 0 succeeded")
		} else if le, ok := err.(*LotteryLimitError); !ok || le.Kind != "quota" {
			t.Fatalf("quota err = %v", err)
		}
		var uid int64
		if err := db.QueryRow("SELECT id FROM users WHERE username='racer'").Scan(&uid); err != nil {
			t.Fatal(err)
		}
		racer := LotteryDrawRequest{UserID: uid, DefaultPerUser: 100,
			DayStart: "2000-01-01 00:00:00", DayEnd: "2100-01-01 00:00:00",
			WeekStart: "2000-01-01 00:00:00", WeekEnd: "2100-01-01 00:00:00"}
		if err := m.SetUserQuota(ctx, uid, 100); err != nil {
			t.Fatal(err)
		}
		racer.DailyLimit = 1
		if _, err := m.DrawLottery(ctx, racer); err == nil {
			t.Fatal("daily limit not enforced")
		} else if le, ok := err.(*LotteryLimitError); !ok || le.Kind != "daily" {
			t.Fatalf("daily err = %v", err)
		}
		racer.DailyLimit = 0
		racer.WeekLimit = 1
		if _, err := m.DrawLottery(ctx, racer); err == nil {
			t.Fatal("week limit not enforced")
		} else if le, ok := err.(*LotteryLimitError); !ok || le.Kind != "week" {
			t.Fatalf("week err = %v", err)
		}
		racer.WeekLimit = 0
		racer.DailyTotalLimit = 1
		if _, err := m.DrawLottery(ctx, racer); err == nil {
			t.Fatal("daily total limit not enforced")
		} else if le, ok := err.(*LotteryLimitError); !ok || le.Kind != "total" {
			t.Fatalf("total err = %v", err)
		}
	})

	t.Run("lottery_no_stock_and_delete_all", func(t *testing.T) {
		// The race subtest left only its prize active; deactivate it too.
		mustExec(t, db, "UPDATE lottery_prizes SET is_active = 0")
		if _, err := m.DrawLottery(ctx, LotteryDrawRequest{UserID: 2, DefaultPerUser: 100,
			DayStart: "2000-01-01 00:00:00", DayEnd: "2100-01-01 00:00:00",
			WeekStart: "2000-01-01 00:00:00", WeekEnd: "2100-01-01 00:00:00"}); err != ErrLotteryNoStock {
			t.Fatalf("no stock err = %v, want ErrLotteryNoStock", err)
		}
		// The race subtest already deleted prize 1's codes; one draw remains.
		if n, err := m.DeleteCodes(ctx, 1, "all"); err != nil || n != 0 {
			t.Fatalf("DeleteCodes all = %d %v", n, err)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM lottery_draws WHERE prize_id=1"); n != 0 {
			t.Fatalf("draws left after DeleteCodes all = %d", n)
		}
		if _, err := m.DeletePrize(ctx, 1); err != nil {
			t.Fatalf("DeletePrize after clearing draws: %v", err)
		}
	})

	t.Run("cascade_group_delete", func(t *testing.T) {
		if err := m.DeleteGroup(ctx, 2); err != nil {
			t.Fatal(err)
		}
		for _, table := range []string{"social_messages", "social_group_members", "social_reads", "social_mutes", "social_user_mutes"} {
			if n := count(t, db, "SELECT COUNT(*) FROM "+table+" WHERE group_id=2"); n != 0 {
				t.Errorf("%s rows left for group 2: %d", table, n)
			}
		}
		if n := count(t, db, "SELECT COUNT(*) FROM ws_client_msgs WHERE group_id=2"); n != 0 {
			t.Errorf("ws_client_msgs rows left for group 2: %d", n)
		}
	})

	t.Run("delete_user_sessions", func(t *testing.T) {
		// PHP admin_user_delete only removes sessions and the users row; the Go
		// store mirrors that. PM rows survive and are reported as a gap, not
		// asserted as correct.
		if err := m.DeleteUser(ctx, 4); err != nil {
			t.Fatal(err)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM sessions WHERE user_id=4"); n != 0 {
			t.Errorf("sessions rows left for user 4: %d", n)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM social_pms WHERE user_a=4 OR user_b=4"); n != 0 {
			t.Logf("known gap: %d social_pms rows remain after DeleteUser (PHP parity)", n)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM social_pm_messages WHERE from_user=4 OR to_user=4"); n != 0 {
			t.Logf("known gap: %d social_pm_messages rows remain after DeleteUser (PHP parity)", n)
		}
	})

	t.Run("cascade_app_and_category", func(t *testing.T) {
		if err := m.DeleteApp(ctx, 1); err != nil {
			t.Fatal(err)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM pan_links WHERE app_id=1"); n != 0 {
			t.Errorf("pan_links rows left for app 1: %d", n)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM clicks WHERE link_id IN (1,2)"); n != 0 {
			t.Errorf("clicks rows left for app 1 links: %d", n)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM banners WHERE app_id=1"); n != 0 {
			t.Errorf("banners still point at app 1: %d", n)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM apps WHERE pack_id=1"); n != 0 {
			t.Errorf("apps still point at pack 1: %d", n)
		}
		if err := m.DeleteCategory(ctx, 1); err != nil {
			t.Fatal(err)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM categories WHERE parent_id=1"); n != 0 {
			t.Errorf("child categories left under 1: %d", n)
		}
		if n := count(t, db, "SELECT COUNT(*) FROM apps WHERE category_id=1"); n != 0 {
			t.Errorf("apps still point at category 1: %d", n)
		}
	})

	t.Run("time_roundtrip", func(t *testing.T) {
		now := time.Now().Truncate(time.Second)
		if err := m.InsertEmailCode(ctx, EmailCode{Email: "t@example.com", Code: "1",
			Purpose: "register", IP: "9.9.9.9", ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatal(err)
		}
		got, ok, err := m.LastEmailCodeAt(ctx, "t@example.com", "register")
		if err != nil || !ok {
			t.Fatalf("LastEmailCodeAt: %v %v", ok, err)
		}
		if d := got.Sub(now); d > 2*time.Second || d < -2*time.Second {
			t.Fatalf("LastEmailCodeAt = %v, want about %v", got, now)
		}
		// The wire contract is "YYYY-MM-DD HH:MM:SS", so the value returned by
		// a DATETIME column must not be RFC3339.
		last, err := m.LastMessages(ctx, []int64{1})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := time.ParseInLocation("2006-01-02 15:04:05", last[1].CreatedAt, time.Local); err != nil {
			t.Fatalf("created_at = %q, not the contract format: %v", last[1].CreatedAt, err)
		}
	})
}

// TestMySQLResetPasswordConsumesCodeAtomically proves the code burn and the
// password/session change are one transaction: a failure after the code was
// tentatively consumed rolls back and the same code still works on retry.
func TestMySQLResetPasswordConsumesCodeAtomically(t *testing.T) {
	m := openLiveDB(t)
	db := m.db
	resetLiveSchema(t, db)
	seedFixtures(t, db)
	ctx := context.Background()

	mustExec(t, db, `INSERT INTO email_codes (id,email,code,purpose,ip,expires_at) VALUES
	  (1,'alice@example.com','123456','reset','1.2.3.4',DATE_ADD(NOW(), INTERVAL 5 MINUTE))`)

	// Unknown user: the transaction fails after the code update, so the rollback
	// must leave both the code and the sessions untouched.
	if err := m.ResetUserPassword(ctx, 9999, "hash", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown user reset = %v, want ErrNotFound", err)
	}
	if n := count(t, db, "SELECT COUNT(*) FROM email_codes WHERE id=1 AND used=0"); n != 1 {
		t.Fatalf("code consumed by a failed reset: used rows = %d", n)
	}
	if n := count(t, db, "SELECT COUNT(*) FROM sessions WHERE user_id=2"); n != 1 {
		t.Fatalf("sessions touched by a failed reset: %d", n)
	}

	// Retrying with the same code and a real user commits everything.
	if err := m.ResetUserPassword(ctx, 2, "new-hash", 1); err != nil {
		t.Fatalf("retry: %v", err)
	}
	if n := count(t, db, "SELECT COUNT(*) FROM email_codes WHERE id=1 AND used=1"); n != 1 {
		t.Fatalf("code not consumed: %d", n)
	}
	if n := count(t, db, "SELECT COUNT(*) FROM sessions WHERE user_id=2"); n != 0 {
		t.Fatalf("sessions after reset = %d, want 0", n)
	}
	if n := count(t, db, "SELECT COUNT(*) FROM users WHERE id=2 AND password='new-hash' AND token IS NULL"); n != 1 {
		t.Fatalf("password/token not updated: %d", n)
	}
	// A second request with the same code is refused (already used).
	if err := m.ResetUserPassword(ctx, 2, "other", 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("reused code = %v, want ErrNotFound", err)
	}
}

func messageIDs(rows []Message) []int64 {
	out := make([]int64, len(rows))
	for i := range rows {
		out[i] = rows[i].ID
	}
	return out
}
