package store

// Live MySQL tests. They only run when FENGLING_TEST_DSN points at a local
// MySQL/MariaDB database whose name ends in _test; CI leaves the variable unset
// and every test below skips. No build tag is needed because nothing is
// compiled-out: `go test ./...` stays green without a database.

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	mysqldrv "github.com/go-sql-driver/mysql"

	"github.com/fengling/share-server/internal/migrate"
)

func openLiveDB(t *testing.T) *MySQL {
	t.Helper()
	dsn := os.Getenv("FENGLING_TEST_DSN")
	if dsn == "" {
		t.Skip("FENGLING_TEST_DSN not set: live MySQL tests skipped")
	}
	cfg, err := mysqldrv.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse FENGLING_TEST_DSN: %v", err)
	}
	if !strings.HasSuffix(cfg.DBName, "_test") {
		t.Fatalf("refusing to reset database %q: name must end in _test", cfg.DBName)
	}
	// Use the production constructor so the DSN guard and pool settings are
	// part of the live test too.
	m, err := OpenMySQL(dsn)
	if err != nil {
		t.Fatalf("OpenMySQL: %v", err)
	}
	// The HTTP live tests share this database. A server-side advisory lock keeps
	// the two packages from resetting the schema under each other when
	// `go test ./...` runs packages in parallel.
	conn, err := m.db.Conn(context.Background())
	if err != nil {
		t.Fatalf("lock conn: %v", err)
	}
	var locked int
	if err := conn.QueryRowContext(context.Background(), "SELECT GET_LOCK('fengling_live_schema', 120)").Scan(&locked); err != nil || locked != 1 {
		t.Fatalf("GET_LOCK: %v (got %d)", err, locked)
	}
	t.Cleanup(func() {
		_, _ = conn.ExecContext(context.Background(), "SELECT RELEASE_LOCK('fengling_live_schema')")
		_ = conn.Close()
		_ = m.Close()
	})
	return m
}

// resetLiveSchema drops every table in the test database and applies the Go
// baseline migration through migrate.Statements, so the test also proves the
// baseline runs on a real server.
func resetLiveSchema(t *testing.T, db *sql.DB) {
	t.Helper()
	if _, err := db.Exec("SET FOREIGN_KEY_CHECKS = 0"); err != nil {
		t.Fatal(err)
	}
	rows, err := db.Query("SHOW TABLES")
	if err != nil {
		t.Fatal(err)
	}
	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			t.Fatal(err)
		}
		tables = append(tables, name)
	}
	rows.Close()
	for _, name := range tables {
		if _, err := db.Exec("DROP TABLE IF EXISTS `" + strings.ReplaceAll(name, "`", "``") + "`"); err != nil {
			t.Fatalf("drop %s: %v", name, err)
		}
	}
	if _, err := db.Exec(migrate.SchemaMigrationsDDL); err != nil {
		t.Fatalf("schema_migrations: %v", err)
	}
	migs, err := migrate.Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range migs {
		for i, stmt := range migrate.Statements(m.UpSQL) {
			if _, err := db.Exec(stmt); err != nil {
				t.Fatalf("migration %04d statement %d: %v\n%s", m.Version, i, err, stmt)
			}
		}
	}
}

func mustExec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
}

func int64p(v int64) *int64 { return &v }
func strp(v string) *string { return &v }
func intp(v int) *int       { return &v }

// TestMySQLSmokeEmptyAndWrites runs every store method against a real server.
// The first half uses an empty schema (syntax, table and column names), the
// second half writes a minimal graph and reads it back.
func TestMySQLSmokeEmptyAndWrites(t *testing.T) {
	m := openLiveDB(t)
	db := m.db
	resetLiveSchema(t, db)
	ctx := context.Background()

	t.Run("auth", func(t *testing.T) {
		if _, err := m.FindUserByLogin(ctx, "nobody"); err != ErrNotFound {
			t.Fatalf("FindUserByLogin empty: %v", err)
		}
		if _, err := m.FindUserByToken(ctx, "nope"); err != ErrNotFound {
			t.Fatalf("FindUserByToken empty: %v", err)
		}
		if _, err := m.FindUserByID(ctx, 42); err != ErrNotFound {
			t.Fatalf("FindUserByID empty: %v", err)
		}
		id, err := m.CreateUser(ctx, NewUser{Username: "smoke", PasswordHash: "x", Nickname: "Smoke",
			Email: "smoke@example.com", Role: "admin", IsActive: 1})
		if err != nil {
			t.Fatalf("CreateUser: %v", err)
		}
		if _, err := m.FindUserByLogin(ctx, "smoke@example.com"); err != nil {
			t.Fatalf("FindUserByLogin email: %v", err)
		}
		if err := m.UpdateUserToken(ctx, id, "tok"); err != nil {
			t.Fatalf("UpdateUserToken: %v", err)
		}
		if u, err := m.FindUserByToken(ctx, "tok"); err != nil || u.ID != id {
			t.Fatalf("FindUserByToken legacy: %v %+v", err, u)
		}
		if err := m.CreateSession(ctx, id, "tok2"); err != nil {
			t.Fatalf("CreateSession: %v", err)
		}
		if u, err := m.FindUserByToken(ctx, "tok2"); err != nil || u.ID != id {
			t.Fatalf("FindUserByToken session: %v %+v", err, u)
		}
		if err := m.DeleteSessionByToken(ctx, "tok2"); err != nil {
			t.Fatalf("DeleteSessionByToken: %v", err)
		}
		if err := m.ClearUserTokenIfMatch(ctx, "tok"); err != nil {
			t.Fatalf("ClearUserTokenIfMatch: %v", err)
		}
		if err := m.PushNotification(ctx, id, "hi", "body", "system"); err != nil {
			t.Fatalf("PushNotification: %v", err)
		}
		if ok, err := m.EmailExists(ctx, "smoke@example.com"); err != nil || !ok {
			t.Fatalf("EmailExists: %v %v", ok, err)
		}
		if ok, err := m.UsernameExists(ctx, "smoke"); err != nil || !ok {
			t.Fatalf("UsernameExists: %v %v", ok, err)
		}
		if _, ok, err := m.LastEmailCodeAt(ctx, "e@example.com", "register"); err != nil || ok {
			t.Fatalf("LastEmailCodeAt empty: %v %v", ok, err)
		}
		now := time.Now()
		if err := m.InsertEmailCode(ctx, EmailCode{Email: "e@example.com", Code: "123456",
			Purpose: "register", IP: "127.0.0.1", ExpiresAt: now.Add(time.Hour)}); err != nil {
			t.Fatalf("InsertEmailCode: %v", err)
		}
		if _, ok, err := m.LastEmailCodeAt(ctx, "e@example.com", "register"); err != nil || !ok {
			t.Fatalf("LastEmailCodeAt: %v %v", ok, err)
		}
		if n, err := m.CountEmailCodesSince(ctx, "e@example.com", "register", now.Add(-time.Minute)); err != nil || n != 1 {
			t.Fatalf("CountEmailCodesSince: %d %v", n, err)
		}
		if n, err := m.CountEmailCodesByIPSince(ctx, "127.0.0.1", now.Add(-time.Minute)); err != nil || n != 1 {
			t.Fatalf("CountEmailCodesByIPSince: %d %v", n, err)
		}
		c, err := m.ActiveEmailCode(ctx, "e@example.com", "register")
		if err != nil {
			t.Fatalf("ActiveEmailCode: %v", err)
		}
		if err := m.IncrementEmailCodeTries(ctx, c.ID); err != nil {
			t.Fatalf("IncrementEmailCodeTries: %v", err)
		}
		if err := m.MarkEmailCodeUsed(ctx, c.ID); err != nil {
			t.Fatalf("MarkEmailCodeUsed: %v", err)
		}
		if err := m.InsertCaptcha(ctx, "cap", "abc", "127.0.0.1", now.Add(time.Hour)); err != nil {
			t.Fatalf("InsertCaptcha: %v", err)
		}
		if ok, err := m.ConsumeCaptcha(ctx, "cap", "ABC"); err != nil || !ok {
			t.Fatalf("ConsumeCaptcha: %v %v", ok, err)
		}
	})

	var catID, appID, linkID, bannerID, contribID int64
	t.Run("content", func(t *testing.T) {
		if _, err := m.ListCategories(ctx); err != nil {
			t.Fatalf("ListCategories: %v", err)
		}
		if _, err := m.ListApps(ctx, AppFilter{}); err != nil {
			t.Fatalf("ListApps: %v", err)
		}
		if _, err := m.ListBanners(ctx); err != nil {
			t.Fatalf("ListBanners: %v", err)
		}
		if _, err := m.ListContributors(ctx); err != nil {
			t.Fatalf("ListContributors: %v", err)
		}
		if _, _, err := m.GetSetting(ctx, "latest_version"); err != nil {
			t.Fatalf("GetSetting: %v", err)
		}
		if err := m.InsertCrashReport(ctx, CrashReport{Device: "d", AndroidVersion: "14",
			AppVersion: "1", Stack: "s", IP: "127.0.0.1"}); err != nil {
			t.Fatalf("InsertCrashReport: %v", err)
		}
		if err := m.InsertHarmReport(ctx, HarmReport{AppID: 0, AppName: "a", Content: "c",
			Contact: "q", IP: "127.0.0.1"}); err != nil {
			t.Fatalf("InsertHarmReport: %v", err)
		}
		if _, err := m.CountHarmReports(ctx, "127.0.0.1", nil, time.Now().Add(-time.Hour)); err != nil {
			t.Fatalf("CountHarmReports: %v", err)
		}
		if _, err := m.Stats(ctx); err != nil {
			t.Fatalf("Stats: %v", err)
		}

		id, err := m.CreateCategory(ctx, NewCategory{Name: "cat", Color: "#fff", Icon: "i", SortOrder: 1})
		if err != nil {
			t.Fatalf("CreateCategory: %v", err)
		}
		catID = id
		if ok, err := m.CategoryExists(ctx, catID); err != nil || !ok {
			t.Fatalf("CategoryExists: %v %v", ok, err)
		}
		if ok, err := m.CategoryNameExists(ctx, "cat", 0); err != nil || !ok {
			t.Fatalf("CategoryNameExists: %v %v", ok, err)
		}
		appID, err = m.CreateApp(ctx, NewApp{CategoryID: &catID, Name: "app", Icon: "i", Version: "1",
			Description: "d", Screenshots: `["a.png"]`, ContributorQQ: "1001", PackageName: "p",
			Rating: 4.5, SortOrder: 1, IsActive: 1, IsTop: 1, IsFeatured: 1,
			ReleaseDate: strp("2026-01-02"), NewUntil: strp("2030-01-02 00:00:00")})
		if err != nil {
			t.Fatalf("CreateApp: %v", err)
		}
		if ok, err := m.AppExists(ctx, appID); err != nil || !ok {
			t.Fatalf("AppExists: %v %v", ok, err)
		}
		if _, err := m.GetAppDetail(ctx, appID, true); err != nil {
			t.Fatalf("GetAppDetail: %v", err)
		}
		if _, err := m.ListApps(ctx, AppFilter{CategoryID: catID, Keyword: "app", IncludeInactive: true}); err != nil {
			t.Fatalf("ListApps filters: %v", err)
		}
		linkID, err = m.CreateLink(ctx, NewLink{AppID: appID, PanType: "uc", Label: "l", URL: "u", Password: "p"})
		if err != nil {
			t.Fatalf("CreateLink: %v", err)
		}
		if _, err := m.ClickLink(ctx, linkID, "1.2.3.4", "ua", "ref"); err != nil {
			t.Fatalf("ClickLink: %v", err)
		}
		bannerID, err = m.CreateBanner(ctx, NewBanner{Image: "img", Title: "t", AppID: &appID,
			URL: "u", SortOrder: 1, IsActive: 1})
		if err != nil {
			t.Fatalf("CreateBanner: %v", err)
		}
		contribID, err = m.CreateContributor(ctx, NewContributor{QQ: "1001", Name: "n", Bio: "b", SortOrder: 1})
		if err != nil {
			t.Fatalf("CreateContributor: %v", err)
		}
		if ok, err := m.ContributorQQExists(ctx, "1001", 0); err != nil || !ok {
			t.Fatalf("ContributorQQExists: %v %v", ok, err)
		}
		if _, err := m.ListContributors(ctx); err != nil {
			t.Fatalf("ListContributors data: %v", err)
		}
		if _, err := m.ListBanners(ctx); err != nil {
			t.Fatalf("ListBanners data: %v", err)
		}
		if _, err := m.Stats(ctx); err != nil {
			t.Fatalf("Stats data: %v", err)
		}

		if err := m.UpdateCategory(ctx, catID, CategoryUpdate{Name: strp("cat2"), SortOrder: int64p(2)}); err != nil {
			t.Fatalf("UpdateCategory: %v", err)
		}
		if err := m.UpdateApp(ctx, appID, AppUpdate{Name: strp("app2"), Rating: float64p(4.0),
			SetCategory: true, CategoryID: &catID, SetPack: true, SetRelease: true,
			ReleaseDate: strp("2026-02-02"), SetNewUntil: true, NewUntil: strp("2030-02-02 00:00:00")}); err != nil {
			t.Fatalf("UpdateApp: %v", err)
		}
		if err := m.UpdateLink(ctx, linkID, LinkUpdate{Label: strp("l2"), SortOrder: int64p(2)}); err != nil {
			t.Fatalf("UpdateLink: %v", err)
		}
		if err := m.UpdateBanner(ctx, bannerID, BannerUpdate{Title: strp("t2"), SetApp: true, AppID: &appID}); err != nil {
			t.Fatalf("UpdateBanner: %v", err)
		}
		if err := m.UpdateContributor(ctx, contribID, ContributorUpdate{Name: strp("n2"), SortOrder: int64p(2)}); err != nil {
			t.Fatalf("UpdateContributor: %v", err)
		}
		if err := m.SetSettingValue(ctx, "smoke_key", "v1"); err != nil {
			t.Fatalf("SetSettingValue: %v", err)
		}
		if err := m.DeleteLink(ctx, linkID); err != nil {
			t.Fatalf("DeleteLink: %v", err)
		}
		if err := m.DeleteBanner(ctx, bannerID); err != nil {
			t.Fatalf("DeleteBanner: %v", err)
		}
		if err := m.DeleteContributor(ctx, contribID); err != nil {
			t.Fatalf("DeleteContributor: %v", err)
		}
		if err := m.DeleteApp(ctx, appID); err != nil {
			t.Fatalf("DeleteApp: %v", err)
		}
		if err := m.DeleteCategory(ctx, catID); err != nil {
			t.Fatalf("DeleteCategory: %v", err)
		}
	})

	var groupID, msgID int64
	t.Run("social", func(t *testing.T) {
		if _, err := m.ListActiveGroups(ctx); err != nil {
			t.Fatalf("ListActiveGroups: %v", err)
		}
		g, err := m.CreateGroup(ctx, NewGroup{Name: "g-smoke", Icon: "i", Description: "d",
			Notice: "n", SortOrder: 1, IsActive: 1, AllMuted: 0})
		if err != nil {
			t.Fatalf("CreateGroup: %v", err)
		}
		groupID = g
		if _, err := m.GetGroup(ctx, groupID); err != nil {
			t.Fatalf("GetGroup: %v", err)
		}
		if _, err := m.ListAllGroups(ctx); err != nil {
			t.Fatalf("ListAllGroups: %v", err)
		}
		if ok, err := m.GroupNameExists(ctx, "g-smoke", 0); err != nil || !ok {
			t.Fatalf("GroupNameExists: %v %v", ok, err)
		}
		if err := m.UpdateGroup(ctx, groupID, AdminGroupUpdate{Name: strp("g-smoke-2"), AllMuted: int64p(1)}); err != nil {
			t.Fatalf("UpdateGroup: %v", err)
		}
		uid, err := m.CreateUser(ctx, NewUser{Username: "social-u", PasswordHash: "x", Nickname: "U", Role: "admin", IsActive: 1})
		if err != nil {
			t.Fatalf("CreateUser social: %v", err)
		}
		if ok, err := m.JoinGroup(ctx, groupID, uid, "owner"); err != nil || !ok {
			t.Fatalf("JoinGroup: %v %v", ok, err)
		}
		if ok, err := m.IsMember(ctx, groupID, uid); err != nil || !ok {
			t.Fatalf("IsMember: %v %v", ok, err)
		}
		if _, err := m.GroupMemberIDs(ctx, groupID, 0); err != nil {
			t.Fatalf("GroupMemberIDs: %v", err)
		}
		if _, _, err := m.ListMembers(ctx, groupID, "", 0, 10); err != nil {
			t.Fatalf("ListMembers: %v", err)
		}
		if _, _, err := m.GroupCounts(ctx, []int64{groupID}); err != nil {
			t.Fatalf("GroupCounts: %v", err)
		}
		if _, _, err := m.AdminGroupCounts(ctx, []int64{groupID}); err != nil {
			t.Fatalf("AdminGroupCounts: %v", err)
		}
		if _, err := m.MemberGroupIDs(ctx, uid); err != nil {
			t.Fatalf("MemberGroupIDs: %v", err)
		}
		if err := m.SetGroupMute(ctx, groupID, uid, true); err != nil {
			t.Fatalf("SetGroupMute on: %v", err)
		}
		if _, err := m.MutedGroupIDs(ctx, uid); err != nil {
			t.Fatalf("MutedGroupIDs: %v", err)
		}
		if _, err := m.MutedUserIDs(ctx, groupID); err != nil {
			t.Fatalf("MutedUserIDs: %v", err)
		}
		if err := m.SetGroupMute(ctx, groupID, uid, false); err != nil {
			t.Fatalf("SetGroupMute off: %v", err)
		}
		if err := m.SetAllMuted(ctx, groupID, 1); err != nil {
			t.Fatalf("SetAllMuted: %v", err)
		}
		if err := m.SetGroupNotice(ctx, groupID, "notice"); err != nil {
			t.Fatalf("SetGroupNotice: %v", err)
		}

		msgID, err = m.InsertGroupMessage(ctx, NewMessage{GroupID: groupID, UserID: uid, Content: "hello",
			Image: "i.png", ImageW: 1, ImageH: 2, AtUsers: "0,2", MsgType: ""})
		if err != nil {
			t.Fatalf("InsertGroupMessage: %v", err)
		}
		if _, err := m.InsertSystemMessage(ctx, groupID, uid, "system"); err != nil {
			t.Fatalf("InsertSystemMessage: %v", err)
		}
		for _, q := range []MessageQuery{{GroupID: groupID, Limit: 10},
			{GroupID: groupID, BeforeID: msgID + 1}, {GroupID: groupID, AfterID: 0},
			{GroupID: groupID, AroundID: msgID}} {
			if _, err := m.ListMessages(ctx, q); err != nil {
				t.Fatalf("ListMessages %+v: %v", q, err)
			}
		}
		if _, err := m.CountMessagesBefore(ctx, groupID, msgID); err != nil {
			t.Fatalf("CountMessagesBefore: %v", err)
		}
		if _, err := m.QuoteMessages(ctx, []int64{msgID}); err != nil {
			t.Fatalf("QuoteMessages: %v", err)
		}
		if ok, err := m.QuoteExists(ctx, msgID, groupID); err != nil || !ok {
			t.Fatalf("QuoteExists: %v %v", ok, err)
		}
		if _, err := m.GetMessageMeta(ctx, msgID); err != nil {
			t.Fatalf("GetMessageMeta: %v", err)
		}
		if _, err := m.GroupAdmins(ctx, groupID); err != nil {
			t.Fatalf("GroupAdmins: %v", err)
		}
		if _, err := m.UnreadMap(ctx, uid); err != nil {
			t.Fatalf("UnreadMap: %v", err)
		}
		if _, err := m.MentionMap(ctx, uid); err != nil {
			t.Fatalf("MentionMap: %v", err)
		}
		if _, err := m.LastMessages(ctx, []int64{groupID}); err != nil {
			t.Fatalf("LastMessages: %v", err)
		}
		if _, _, err := m.ListImages(ctx, groupID, 0, 10); err != nil {
			t.Fatalf("ListImages: %v", err)
		}
		if _, err := m.LatestMessageID(ctx, groupID); err != nil {
			t.Fatalf("LatestMessageID: %v", err)
		}
		if _, err := m.SetRead(ctx, uid, groupID, msgID); err != nil {
			t.Fatalf("SetRead: %v", err)
		}
		if _, ok, err := m.LastUserMessageAt(ctx, uid, groupID); err != nil || !ok {
			t.Fatalf("LastUserMessageAt: %v %v", ok, err)
		}
		if err := m.RecallMessage(ctx, msgID, uid); err != nil {
			t.Fatalf("RecallMessage: %v", err)
		}
		if err := m.SaveClientMessage(ctx, uid, "c1", SentMessage{ID: msgID, GroupID: groupID}); err != nil {
			t.Fatalf("SaveClientMessage: %v", err)
		}
		if _, err := m.FindClientMessage(ctx, uid, "c1"); err != nil {
			t.Fatalf("FindClientMessage: %v", err)
		}
		if err := m.UpsertUserMute(ctx, UserMuteInput{UserID: uid, GroupID: groupID,
			UntilAt: strp("2030-01-01 00:00:00"), Reason: "r", CreatedBy: uid}); err != nil {
			t.Fatalf("UpsertUserMute: %v", err)
		}
		if _, err := m.UserMuteState(ctx, uid, groupID); err != nil {
			t.Fatalf("UserMuteState: %v", err)
		}
		if _, err := m.DeleteUserMute(ctx, uid, groupID); err != nil {
			t.Fatalf("DeleteUserMute: %v", err)
		}
		if err := m.MergeNotification(ctx, uid, "t", "c", "system", "l"); err != nil {
			t.Fatalf("MergeNotification: %v", err)
		}
		if err := m.PushNotificationLink(ctx, uid, "t2", "c2", "system", "l2"); err != nil {
			t.Fatalf("PushNotificationLink: %v", err)
		}
		if _, err := m.DeleteSocialMessage(ctx, msgID); err != nil {
			t.Fatalf("DeleteSocialMessage: %v", err)
		}
		if _, err := m.ClearSocialMessages(ctx, &groupID, ""); err != nil {
			t.Fatalf("ClearSocialMessages: %v", err)
		}
		if _, err := m.LeaveGroup(ctx, groupID, uid); err != nil {
			t.Fatalf("LeaveGroup: %v", err)
		}
		if err := m.DeleteGroup(ctx, groupID); err != nil {
			t.Fatalf("DeleteGroup: %v", err)
		}
	})

	t.Run("pm", func(t *testing.T) {
		a, err := m.CreateUser(ctx, NewUser{Username: "pm-a", PasswordHash: "x", Nickname: "A", IsActive: 1})
		if err != nil {
			t.Fatal(err)
		}
		b, err := m.CreateUser(ctx, NewUser{Username: "pm-b", PasswordHash: "x", Nickname: "B", IsActive: 1})
		if err != nil {
			t.Fatal(err)
		}
		conv, err := m.EnsureConversation(ctx, a, b)
		if err != nil {
			t.Fatalf("EnsureConversation: %v", err)
		}
		if again, err := m.EnsureConversation(ctx, b, a); err != nil || again != conv {
			t.Fatalf("EnsureConversation idempotent: %d %v", again, err)
		}
		if _, err := m.GetConversation(ctx, conv); err != nil {
			t.Fatalf("GetConversation: %v", err)
		}
		mid, err := m.InsertPMMessage(ctx, NewPMMessage{ConvID: conv, FromUser: a, ToUser: b, Content: "hi"})
		if err != nil {
			t.Fatalf("InsertPMMessage: %v", err)
		}
		if err := m.UpdateConversationLast(ctx, conv, mid); err != nil {
			t.Fatalf("UpdateConversationLast: %v", err)
		}
		for _, q := range []PMMessageQuery{{ConvID: conv, Limit: 10}, {ConvID: conv, BeforeID: mid + 1},
			{ConvID: conv, AfterID: 0}, {ConvID: conv, AroundID: mid}} {
			if _, err := m.ListPMMessages(ctx, q); err != nil {
				t.Fatalf("ListPMMessages %+v: %v", q, err)
			}
		}
		if _, err := m.ListConversations(ctx, a); err != nil {
			t.Fatalf("ListConversations: %v", err)
		}
		if _, err := m.CountPMMessagesBefore(ctx, conv, mid); err != nil {
			t.Fatalf("CountPMMessagesBefore: %v", err)
		}
		if _, err := m.LatestPMMessageID(ctx, conv); err != nil {
			t.Fatalf("LatestPMMessageID: %v", err)
		}
		if _, err := m.PMessagesByIDs(ctx, []int64{mid}); err != nil {
			t.Fatalf("PMessagesByIDs: %v", err)
		}
		if _, err := m.PMUnreadMap(ctx, b); err != nil {
			t.Fatalf("PMUnreadMap: %v", err)
		}
		if _, err := m.SetPMRead(ctx, b, conv, mid); err != nil {
			t.Fatalf("SetPMRead: %v", err)
		}
		if _, ok, err := m.LastUserPMMessageAt(ctx, a); err != nil || !ok {
			t.Fatalf("LastUserPMMessageAt: %v %v", ok, err)
		}
		if err := m.SavePMClientMessage(ctx, a, "pc1", SentPM{ID: mid, ConvID: conv}); err != nil {
			t.Fatalf("SavePMClientMessage: %v", err)
		}
		if _, err := m.FindPMClientMessage(ctx, a, "pc1"); err != nil {
			t.Fatalf("FindPMClientMessage: %v", err)
		}
		if _, err := m.GetPMMessageMeta(ctx, mid); err != nil {
			t.Fatalf("GetPMMessageMeta: %v", err)
		}
		if err := m.RecallPMMessage(ctx, mid, a); err != nil {
			t.Fatalf("RecallPMMessage: %v", err)
		}
		if _, _, err := m.AdminPMConversations(ctx, "", 0, 10); err != nil {
			t.Fatalf("AdminPMConversations: %v", err)
		}
		if _, _, err := m.AdminPMMessages(ctx, conv, "", 0, 10); err != nil {
			t.Fatalf("AdminPMMessages: %v", err)
		}
		if _, err := m.DeletePMMessage(ctx, mid); err != nil {
			t.Fatalf("DeletePMMessage: %v", err)
		}
		if _, err := m.ClearPMConversation(ctx, conv); err != nil {
			t.Fatalf("ClearPMConversation: %v", err)
		}
	})

	t.Run("profile", func(t *testing.T) {
		id, err := m.CreateUser(ctx, NewUser{Username: "prof", PasswordHash: "x", Nickname: "P", IsActive: 1})
		if err != nil {
			t.Fatal(err)
		}
		if err := m.UpdateUserProfile(ctx, id, strp("P2"), strp("bio"), strp("a.png")); err != nil {
			t.Fatalf("UpdateUserProfile: %v", err)
		}
		if err := m.UpdateUserPassword(ctx, id, "hash"); err != nil {
			t.Fatalf("UpdateUserPassword: %v", err)
		}
		if _, err := m.EmailUsedByOther(ctx, "p@example.com", id); err != nil {
			t.Fatalf("EmailUsedByOther: %v", err)
		}
		if err := m.UpdateUserEmail(ctx, id, "p@example.com"); err != nil {
			t.Fatalf("UpdateUserEmail: %v", err)
		}
		if err := m.SetAvatarIfEmpty(ctx, id, "b.png"); err != nil {
			t.Fatalf("SetAvatarIfEmpty: %v", err)
		}
		if _, err := m.CountUserMessages(ctx, id); err != nil {
			t.Fatalf("CountUserMessages: %v", err)
		}
		if _, err := m.CountSameGroups(ctx, id, id); err != nil {
			t.Fatalf("CountSameGroups: %v", err)
		}
		if _, err := m.FindConversationID(ctx, id, id+1); err != nil {
			t.Fatalf("FindConversationID: %v", err)
		}
		if _, err := m.UserMuteState(ctx, id, 1); err != nil {
			t.Fatalf("UserMuteState: %v", err)
		}
	})

	t.Run("player_notification_admin", func(t *testing.T) {
		if err := m.UpsertPlayerCache(ctx, PlayerCache{QiuID: "q1", Username: "n", Avatar: "a",
			Rank: 1, RankText: "r", Level: "l", MaxLevel: "m", RecordJSON: "{}", RawJSON: "{}"}); err != nil {
			t.Fatalf("UpsertPlayerCache: %v", err)
		}
		if _, err := m.GetPlayerCache(ctx, "q1"); err != nil {
			t.Fatalf("GetPlayerCache: %v", err)
		}
		for _, q := range []string{"q1", "r", "n"} {
			if _, err := m.FindPlayerCache(ctx, q); err != nil {
				t.Fatalf("FindPlayerCache(%s): %v", q, err)
			}
		}
		if err := m.DeletePlayerCache(ctx, "q1"); err != nil {
			t.Fatalf("DeletePlayerCache: %v", err)
		}

		uid, err := m.CreateUser(ctx, NewUser{Username: "notif", PasswordHash: "x", Nickname: "N", IsActive: 1})
		if err != nil {
			t.Fatal(err)
		}
		if err := m.PushNotification(ctx, uid, "t", "c", "lottery"); err != nil {
			t.Fatal(err)
		}
		if _, _, _, _, err := m.ListNotifications(ctx, uid, false, 0, 10); err != nil {
			t.Fatalf("ListNotifications: %v", err)
		}
		if err := m.MarkNotificationsRead(ctx, uid, 0, true); err != nil {
			t.Fatalf("MarkNotificationsRead all: %v", err)
		}
		if err := m.MarkNotificationsRead(ctx, uid, 1, false); err != nil {
			t.Fatalf("MarkNotificationsRead one: %v", err)
		}
		if _, _, err := m.ListAdminNotifications(ctx, "", 0, 10); err != nil {
			t.Fatalf("ListAdminNotifications: %v", err)
		}
		if _, err := m.ActiveUserIDs(ctx); err != nil {
			t.Fatalf("ActiveUserIDs: %v", err)
		}
		if _, err := m.DeleteNotificationByID(ctx, 99999); err != nil {
			t.Fatalf("DeleteNotificationByID: %v", err)
		}
		if _, err := m.DeleteNotification(ctx, uid, 99999); err != nil {
			t.Fatalf("DeleteNotification: %v", err)
		}
		if _, err := m.ClearNotifications(ctx); err != nil {
			t.Fatalf("ClearNotifications: %v", err)
		}

		if _, _, err := m.ListAdminUsers(ctx, AdminUserFilter{Keyword: "notif", Limit: 10}); err != nil {
			t.Fatalf("ListAdminUsers: %v", err)
		}
		if _, err := m.UsernameTaken(ctx, "notif", 0); err != nil {
			t.Fatalf("UsernameTaken: %v", err)
		}
		if _, err := m.EmailTaken(ctx, "no@example.com", 0); err != nil {
			t.Fatalf("EmailTaken: %v", err)
		}
		if err := m.AdminUpdateUser(ctx, uid, AdminUserUpdate{Username: "notif2", Nickname: "N2",
			Email: strp("n2@example.com"), Role: "user", IsActive: 1, Bio: "b", PasswordHash: "h"}); err != nil {
			t.Fatalf("AdminUpdateUser: %v", err)
		}
		if _, err := m.CountActiveAdmins(ctx); err != nil {
			t.Fatalf("CountActiveAdmins: %v", err)
		}
		if err := m.SetUserTags(ctx, uid, "vip,risk"); err != nil {
			t.Fatalf("SetUserTags: %v", err)
		}
		if _, err := m.AllUserTags(ctx); err != nil {
			t.Fatalf("AllUserTags: %v", err)
		}

		if _, err := m.ListCrashReports(ctx, 10); err != nil {
			t.Fatalf("ListCrashReports: %v", err)
		}
		if _, err := m.ListHarmReports(ctx, 10); err != nil {
			t.Fatalf("ListHarmReports: %v", err)
		}
		if err := m.SetHarmReportStatus(ctx, 99999, 1); err != nil {
			t.Fatalf("SetHarmReportStatus: %v", err)
		}
		if err := m.DeleteHarmReport(ctx, 99999); err != nil {
			t.Fatalf("DeleteHarmReport: %v", err)
		}
		if _, err := m.ListVideoRows(ctx); err != nil {
			t.Fatalf("ListVideoRows: %v", err)
		}
		if err := m.ClearVideo(ctx, "social_messages", 99999); err != nil {
			t.Fatalf("ClearVideo: %v", err)
		}
		if err := m.ClearVideo(ctx, "bogus", 1); err == nil {
			t.Fatal("ClearVideo accepted unknown table")
		}
		if _, err := m.CountCleanedVideos(ctx); err != nil {
			t.Fatalf("CountCleanedVideos: %v", err)
		}
		if err := m.DeleteUser(ctx, uid); err != nil {
			t.Fatalf("DeleteUser: %v", err)
		}
	})

	t.Run("lottery", func(t *testing.T) {
		pid, err := m.CreatePrize(ctx, LotteryPrizeInput{Name: "p1", CardType: "d", Description: "d",
			SortOrder: 1, IsActive: 1, Weight: 100})
		if err != nil {
			t.Fatalf("CreatePrize: %v", err)
		}
		if ok, err := m.GetPrizeExists(ctx, pid); err != nil || !ok {
			t.Fatalf("GetPrizeExists: %v %v", ok, err)
		}
		if ok, err := m.PrizeNameExists(ctx, "p1", 0); err != nil || !ok {
			t.Fatalf("PrizeNameExists: %v %v", ok, err)
		}
		if err := m.UpdatePrize(ctx, LotteryPrizeInput{ID: pid, Name: "p1b", CardType: "d",
			Description: "d2", SortOrder: 2, IsActive: 1, Weight: 50}); err != nil {
			t.Fatalf("UpdatePrize: %v", err)
		}
		if _, err := m.ListAdminPrizes(ctx); err != nil {
			t.Fatalf("ListAdminPrizes: %v", err)
		}
		if _, err := m.ListLotteryPrizes(ctx); err != nil {
			t.Fatalf("ListLotteryPrizes: %v", err)
		}
		if _, err := m.ImportCodes(ctx, pid, []string{"c1", "c2", "c1"}); err != nil {
			t.Fatalf("ImportCodes: %v", err)
		}
		if _, _, _, _, err := m.ListAdminCodes(ctx, AdminCodeFilter{Limit: 10}); err != nil {
			t.Fatalf("ListAdminCodes: %v", err)
		}
		if _, err := m.CountPrizeUnused(ctx, pid); err != nil {
			t.Fatalf("CountPrizeUnused: %v", err)
		}
		if _, err := m.PrizeDrawCount(ctx, pid); err != nil {
			t.Fatalf("PrizeDrawCount: %v", err)
		}
		uid, err := m.CreateUser(ctx, NewUser{Username: "draw", PasswordHash: "x", Nickname: "D", IsActive: 1})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := m.GetLotteryUser(ctx, uid); err != nil {
			t.Fatalf("GetLotteryUser: %v", err)
		}
		if err := m.SetUserQuota(ctx, uid, 10); err != nil {
			t.Fatalf("SetUserQuota: %v", err)
		}
		if _, err := m.SetAllQuota(ctx, 10); err != nil {
			t.Fatalf("SetAllQuota: %v", err)
		}
		if err := m.ResetUserQuota(ctx, uid, true); err != nil {
			t.Fatalf("ResetUserQuota: %v", err)
		}
		if _, err := m.ResetAllQuotas(ctx, true); err != nil {
			t.Fatalf("ResetAllQuotas: %v", err)
		}
		res, err := m.DrawLottery(ctx, LotteryDrawRequest{UserID: uid, DefaultPerUser: 10,
			DayStart: "2000-01-01 00:00:00", DayEnd: "2100-01-01 00:00:00",
			WeekStart: "2000-01-01 00:00:00", WeekEnd: "2100-01-01 00:00:00"})
		if err != nil {
			t.Fatalf("DrawLottery: %v", err)
		}
		if res.Code == "" {
			t.Fatal("DrawLottery returned empty code")
		}
		if _, _, err := m.ListLotteryRecords(ctx, uid, 0, 10); err != nil {
			t.Fatalf("ListLotteryRecords: %v", err)
		}
		if _, _, _, err := m.LotteryCounts(ctx, uid, "2000-01-01 00:00:00", "2100-01-01 00:00:00",
			"2000-01-01 00:00:00", "2100-01-01 00:00:00"); err != nil {
			t.Fatalf("LotteryCounts: %v", err)
		}
		if _, err := m.LotteryGlobalCount(ctx, "2000-01-01 00:00:00", "2100-01-01 00:00:00"); err != nil {
			t.Fatalf("LotteryGlobalCount: %v", err)
		}
		if _, _, err := m.LastLotteryDrawAt(ctx, uid); err != nil {
			t.Fatalf("LastLotteryDrawAt: %v", err)
		}
		if _, _, err := m.ListAdminDraws(ctx, pid, "", 0, 10); err != nil {
			t.Fatalf("ListAdminDraws: %v", err)
		}
		if _, err := m.ActivityReset(ctx, "daily", false, false); err != nil {
			t.Fatalf("ActivityReset daily: %v", err)
		}
		if _, err := m.ActivityReset(ctx, "activity", true, true); err != nil {
			t.Fatalf("ActivityReset activity: %v", err)
		}
		if _, err := m.DeleteCodes(ctx, pid, "used"); err != nil {
			t.Fatalf("DeleteCodes used: %v", err)
		}
		if _, err := m.DeleteCodes(ctx, pid, "unused"); err != nil {
			t.Fatalf("DeleteCodes unused: %v", err)
		}
		if _, err := m.DeletePrize(ctx, pid); err != nil {
			t.Fatalf("DeletePrize: %v", err)
		}
	})

	t.Run("schema_objects", func(t *testing.T) {
		var n int
		if err := db.QueryRow("SELECT COUNT(*) FROM information_schema.tables WHERE table_schema = DATABASE()").Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 31 { // 28 domain tables + app_comments (0003) + schema_migrations + 0002 journal
			t.Fatalf("table count = %d, want 31", n)
		}
	})
}

func float64p(v float64) *float64 { return &v }
