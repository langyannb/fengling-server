package httpapi_test

// End-to-end live tests: every action goes through the real HTTP server on top
// of the real MySQL store. FENGLING_TEST_DSN gates the whole file; without it
// every test skips and `go test ./...` stays green.
//
// The fixture graph is the same one the store live tests use, so the ids here
// are stable: admin=1, alice=2, bob=3, carol=4, group 1/2, app 1/2, link 1/2,
// contributor 1, lottery prize 1/2, notification 1..4, pm conv 1/2.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	mysqldrv "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"

	"github.com/fengling/share-server/internal/config"
	accounthandler "github.com/fengling/share-server/internal/handler/account"
	adminhandler "github.com/fengling/share-server/internal/handler/admin"
	adminlotteryhandler "github.com/fengling/share-server/internal/handler/adminlottery"
	adminusershandler "github.com/fengling/share-server/internal/handler/adminusers"
	adminvideohandler "github.com/fengling/share-server/internal/handler/adminvideo"
	authhandler "github.com/fengling/share-server/internal/handler/auth"
	contenthandler "github.com/fengling/share-server/internal/handler/content"
	contentwritehandler "github.com/fengling/share-server/internal/handler/contentwrite"
	lotteryhandler "github.com/fengling/share-server/internal/handler/lottery"
	notificationhandler "github.com/fengling/share-server/internal/handler/notification"
	playerhandler "github.com/fengling/share-server/internal/handler/player"
	pmhandler "github.com/fengling/share-server/internal/handler/pm"
	"github.com/fengling/share-server/internal/handler/realtime"
	socialhandler "github.com/fengling/share-server/internal/handler/social"
	uchandler "github.com/fengling/share-server/internal/handler/uc"
	uploadhandler "github.com/fengling/share-server/internal/handler/upload"
	"github.com/fengling/share-server/internal/httpapi"
	"github.com/fengling/share-server/internal/migrate"
	s3store "github.com/fengling/share-server/internal/s3"
	"github.com/fengling/share-server/internal/store"
)

const livePassword = "secret123"

type captureSender struct {
	to, code, purpose string
	calls             int
}

func (s *captureSender) SendCode(to, code, purpose string) error {
	s.calls++
	s.to, s.code, s.purpose = to, code, purpose
	return nil
}

var (
	liveRequested sync.Map
	liveSucceeded sync.Map
	liveRequests  atomic.Int64
)

type liveEnv struct {
	reg        *httpapi.Registry
	srv        *httpapi.Server
	ts         *httptest.Server
	st         *store.MySQL
	db         *sql.DB
	sender     *captureSender
	adminToken string
	userToken  string // alice
	bobToken   string
}

type liveEnvelope struct {
	Code int             `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
	hasD bool
}

func openLiveEnv(t *testing.T) *liveEnv {
	t.Helper()
	dsn := os.Getenv("FENGLING_TEST_DSN")
	if dsn == "" {
		t.Skip("FENGLING_TEST_DSN not set: live handler tests skipped")
	}
	cfg, err := mysqldrv.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("parse FENGLING_TEST_DSN: %v", err)
	}
	if !strings.HasSuffix(cfg.DBName, "_test") {
		t.Fatalf("refusing to reset database %q: name must end in _test", cfg.DBName)
	}
	st, err := store.OpenMySQL(dsn)
	if err != nil {
		t.Fatalf("OpenMySQL: %v", err)
	}
	db, err := sql.Open("mysql", dsn) // separate tiny handle for fixture SQL
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	// The store live tests use the same database; serialize schema resets across
	// packages with a server-side advisory lock.
	lockConn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("lock conn: %v", err)
	}
	var locked int
	if err := lockConn.QueryRowContext(context.Background(), "SELECT GET_LOCK('fengling_live_schema', 120)").Scan(&locked); err != nil || locked != 1 {
		t.Fatalf("GET_LOCK: %v (got %d)", err, locked)
	}
	t.Cleanup(func() {
		_, _ = lockConn.ExecContext(context.Background(), "SELECT RELEASE_LOCK('fengling_live_schema')")
		_ = lockConn.Close()
		_ = db.Close()
		_ = st.Close()
	})
	resetLiveSchema(t, db)
	seedLiveFixtures(t, db)

	sender := &captureSender{}
	conf := &config.Config{
		Store:          "mysql",
		DSN:            dsn,
		WSURL:          "ws://test/ws",
		ClientIPHeader: "X-Real-IP",
		S3PublicURL:    "https://cdn.example/",
	}
	reg := httpapi.NewRegistry()
	authhandler.Register(reg, sender)
	realtime.Register(reg, conf.WSURL)
	contenthandler.Register(reg, st)
	contentwritehandler.Register(reg, st)
	playerhandler.Register(reg, st)
	accounthandler.Register(reg, st, sender)
	socialhandler.Register(reg, st, nil, conf.S3PublicURL)
	pmhandler.Register(reg, st, nil, conf.S3PublicURL)
	lotteryhandler.Register(reg, st)
	notificationhandler.Register(reg, st)
	// A local S3 stand-in: the upload handlers only need a 200 from the signed
	// PUT, so this covers them without reaching any object store.
	s3srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(s3srv.Close)
	conf.S3PublicURL = s3srv.URL + "/cdn/"
	s3client := s3store.New(s3store.Config{
		Endpoint: s3srv.URL, Bucket: "test", Region: "us-east-1",
		AccessKey: "AK", SecretKey: "SK", PublicURL: conf.S3PublicURL,
	})
	uploadhandler.Register(reg, st, s3client)
	uchandler.Register(reg, st, s3client)
	adminhandler.Register(reg, st, s3client)
	adminlotteryhandler.Register(reg, st)
	adminusershandler.Register(reg, st)
	adminvideohandler.Register(reg, st, s3client)

	if impl, total := reg.Stats(); impl != total {
		t.Fatalf("registry has unimplemented actions: %d/%d, %v", impl, total, reg.Unimplemented())
	}
	env := &liveEnv{
		reg: reg,
		srv: httpapi.New(conf, st, reg,
			slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))),
		st:     st,
		db:     db,
		sender: sender,
	}
	env.ts = httptest.NewServer(env.srv)
	t.Cleanup(env.ts.Close)

	// Real logins: no hand-made tokens. The fixture rows get a known bcrypt
	// hash first so login exercises hash checking, token creation and sessions.
	hash, err := bcrypt.GenerateFromPassword([]byte(livePassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, db, "UPDATE users SET password = ? WHERE id IN (1,2,3,4)", string(hash))
	env.adminToken = env.login(t, "admin")
	env.userToken = env.login(t, "alice")
	env.bobToken = env.login(t, "bob")
	return env
}

func (e *liveEnv) login(t *testing.T, username string) string {
	t.Helper()
	rec := e.do(t, "POST", "login", "", fmt.Sprintf(`{"username":%q,"password":%q}`, username, livePassword), "")
	if rec.status != http.StatusOK || rec.env.Code != 0 {
		t.Fatalf("login %s: status %d code %d msg %q", username, rec.status, rec.env.Code, rec.env.Msg)
	}
	var d struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.env.Data, &d); err != nil {
		t.Fatalf("login %s data: %v", username, err)
	}
	if len(d.Token) != 64 {
		t.Fatalf("login %s token length %d", username, len(d.Token))
	}
	return d.Token
}

type liveResp struct {
	status int
	env    liveEnvelope
	body   string
}

func (e *liveEnv) do(t *testing.T, method, action, query, body, token string) liveResp {
	t.Helper()
	return e.doH(t, method, action, query, body, token, nil)
}

func (e *liveEnv) doH(t *testing.T, method, action, query, body, token string, headers map[string]string) liveResp {
	t.Helper()
	liveRequested.Store(action, true)
	liveRequests.Add(1)
	u := e.ts.URL + "/api.php?action=" + url.QueryEscape(action)
	if query != "" {
		u += "&" + query
	}
	var rdr *strings.Reader
	if body == "" {
		rdr = strings.NewReader("")
	} else {
		rdr = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, u, rdr)
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-Real-IP", "10.0.0.1")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	res, err := e.ts.Client().Do(req)
	if err != nil {
		t.Fatalf("%s: request failed: %v", action, err)
	}
	defer res.Body.Close()
	raw := make([]byte, 0, 512)
	buf := make([]byte, 4096)
	for {
		n, err := res.Body.Read(buf)
		raw = append(raw, buf[:n]...)
		if err != nil {
			break
		}
	}
	var env liveEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("%s: response is not JSON: %v body=%s", action, err, raw)
	}
	_, env.hasD = envelopeKeys(raw)["data"]
	if res.StatusCode == http.StatusOK && env.Code == 0 {
		liveSucceeded.Store(action, true)
	}
	return liveResp{status: res.StatusCode, env: env, body: string(raw)}
}

func envelopeKeys(raw []byte) map[string]json.RawMessage {
	var m map[string]json.RawMessage
	_ = json.Unmarshal(raw, &m)
	return m
}

func (r liveResp) expectOK(t *testing.T, action string) json.RawMessage {
	t.Helper()
	return r.expectOKMsg(t, action, "")
}

func (r liveResp) expectOKMsg(t *testing.T, action, wantMsg string) json.RawMessage {
	t.Helper()
	if r.status != http.StatusOK {
		t.Fatalf("%s: status %d body %s", action, r.status, r.body)
	}
	if r.env.Code != 0 || r.env.Msg != wantMsg {
		t.Fatalf("%s: code %d msg %q, want code 0 msg %q, body %s", action, r.env.Code, r.env.Msg, wantMsg, r.body)
	}
	if !r.env.hasD {
		t.Fatalf("%s: success envelope has no data key: %s", action, r.body)
	}
	checkTimes(t, action, r.env.Data)
	return r.env.Data
}

func (r liveResp) expectErr(t *testing.T, action string, status, code int) {
	t.Helper()
	if r.status != status {
		t.Fatalf("%s: status %d, want %d, body %s", action, r.status, status, r.body)
	}
	if r.env.Code != code {
		t.Fatalf("%s: code %d, want %d, body %s", action, r.env.Code, code, r.body)
	}
	if r.env.hasD {
		t.Fatalf("%s: error envelope carries data: %s", action, r.body)
	}
	if r.env.Msg == "" {
		t.Fatalf("%s: error envelope has empty msg: %s", action, r.body)
	}
}

var datetimeRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}( \d{2}:\d{2}:\d{2})?$`)

// checkTimes walks data and asserts every *_at / release_date / new_until /
// start_date / end_date string is the PHP contract format, not RFC3339.
func checkTimes(t *testing.T, action string, data json.RawMessage) {
	t.Helper()
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatalf("%s: data is not JSON: %v", action, err)
	}
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, child := range x {
				p := path + "." + k
				if s, ok := child.(string); ok && isTimeKey(k) && s != "" {
					if !datetimeRe.MatchString(s) {
						t.Fatalf("%s: %s = %q, want YYYY-MM-DD HH:MM:SS", action, p, s)
					}
					continue
				}
				walk(p, child)
			}
		case []any:
			for i, child := range x {
				walk(fmt.Sprintf("%s[%d]", path, i), child)
			}
		}
	}
	walk("data", v)
}

func isTimeKey(k string) bool {
	if k == "login_time" || k == "daily_reset_time" || k == "duration" {
		return false
	}
	return strings.HasSuffix(k, "_at") || k == "release_date" || k == "new_until" ||
		k == "start_date" || k == "end_date"
}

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
		t.Fatal(err)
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

func mustScalarInt(t *testing.T, db *sql.DB, q string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
	return n
}

func mustScalarString(t *testing.T, db *sql.DB, q string, args ...any) string {
	t.Helper()
	var s string
	if err := db.QueryRow(q, args...).Scan(&s); err != nil {
		t.Fatalf("%v\n%s", err, q)
	}
	return s
}

func seedLiveFixtures(t *testing.T, db *sql.DB) {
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
		  (1,1,1,'m1','',0,'',0,0,'',0,0,0,0,'',0,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (2,1,2,'m2','0',0,'',0,0,'',0,0,0,0,'',0,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (3,1,3,'m3','2',0,'',0,0,'',0,0,0,0,'',0,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (4,1,2,'m4','',0,'x.png',10,20,'',0,0,0,0,'',0,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (5,1,1,'m5','',0,'',0,0,'v.mp4',1,2,3,4,'video',0,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (6,1,2,'system','',0,'',0,0,'',0,0,0,0,'system',0,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (7,1,1,'recalled','',0,'',0,0,'',0,0,0,0,'',1,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (8,1,3,'m8','',4,'',0,0,'',0,0,0,0,'',0,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (9,2,2,'g2m1','',0,'',0,0,'',0,0,0,0,'',0,DATE_SUB(NOW(), INTERVAL 1 HOUR))`,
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
		  (1,1,2,3,'pm1','',0,0,'','',0,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (2,1,2,3,'pm2','',0,0,'','',0,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (3,1,3,2,'pm3','',0,0,'','',0,DATE_SUB(NOW(), INTERVAL 1 HOUR)),
		  (4,2,2,4,'pm4','',0,0,'','',0,DATE_SUB(NOW(), INTERVAL 1 HOUR))`,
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
		`INSERT INTO email_codes (email,code,purpose,ip,expires_at) VALUES
		  ('newbie@example.com','123456','register','10.0.0.1',DATE_ADD(NOW(), INTERVAL 5 MINUTE)),
		  ('alice@example.com','654321','reset','10.0.0.1',DATE_ADD(NOW(), INTERVAL 5 MINUTE))`,
	}
	for _, s := range stmts {
		mustExec(t, db, s)
	}
}

// TestLiveHandlerHarness proves the fixture graph, real login tokens and the
// full HTTP server are wired. Every other live test builds on this.
func TestLiveHandlerHarness(t *testing.T) {
	env := openLiveEnv(t)
	data := env.do(t, "GET", "user_me", "", "", env.userToken).expectOK(t, "user_me")
	var me struct {
		ID        int64  `json:"id"`
		Username  string `json:"username"`
		CreatedAt string `json:"created_at"`
	}
	if err := json.Unmarshal(data, &me); err != nil {
		t.Fatal(err)
	}
	if me.ID != 2 || me.Username != "alice" {
		t.Fatalf("user_me = %+v", me)
	}
	if me.CreatedAt == "" {
		t.Fatal("created_at missing")
	}
	env.do(t, "GET", "admin_users", "", "", env.userToken).expectErr(t, "admin_users", 403, 403)
	env.do(t, "GET", "admin_users", "", "", "").expectErr(t, "admin_users", 401, 401)
	env.do(t, "GET", "admin_users", "", "", env.adminToken).expectOK(t, "admin_users")
}

func dataAs(t *testing.T, action string, data json.RawMessage, v any) {
	t.Helper()
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: data decode: %v (%s)", action, err, data)
	}
}

func (e *liveEnv) doMultipart(t *testing.T, action, token, filename, declaredType string, data []byte, fields map[string]string) liveResp {
	t.Helper()
	liveRequested.Store(action, true)
	liveRequests.Add(1)
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatal(err)
		}
	}
	if filename != "" {
		h := make(textproto.MIMEHeader)
		h.Set("Content-Disposition", `form-data; name="file"; filename="`+filename+`"`)
		h.Set("Content-Type", declaredType)
		part, err := mw.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, e.ts.URL+"/api.php?action="+url.QueryEscape(action), &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-Real-IP", "10.0.0.1")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := e.ts.Client().Do(req)
	if err != nil {
		t.Fatalf("%s: request failed: %v", action, err)
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	var env liveEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("%s: response is not JSON: %v body=%s", action, err, raw)
	}
	_, env.hasD = envelopeKeys(raw)["data"]
	if res.StatusCode == http.StatusOK && env.Code == 0 {
		liveSucceeded.Store(action, true)
	}
	return liveResp{status: res.StatusCode, env: env, body: string(raw)}
}
