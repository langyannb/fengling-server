package httpapi_test

// Auth and account actions: captcha/send_code/register/email_verify run the
// full flow against email_codes and captcha_codes rows in MySQL. The mail
// sender is a capture implementation; every code it receives is then used for
// the next real HTTP call, so no token or code is fabricated.

import (
	"net/http"
	"testing"
)

func TestLiveAuthAndAccount(t *testing.T) {
	env := openLiveEnv(t)

	t.Run("captcha", func(t *testing.T) {
		var d struct {
			Token     string `json:"token"`
			Image     string `json:"image"`
			ExpiresIn int    `json:"expires_in"`
		}
		dataAs(t, "captcha", env.do(t, "GET", "captcha", "", "", "").expectOK(t, "captcha"), &d)
		if len(d.Token) != 32 || d.Image[:22] != "data:image/png;base64," || d.ExpiresIn != 180 {
			t.Fatalf("captcha shape: %+v", d)
		}
		if n := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM captcha_codes WHERE token = ?", d.Token); n != 1 {
			t.Fatalf("captcha row count = %d", n)
		}
	})

	captcha := func(t *testing.T, ip string) (token, code string) {
		var d struct {
			Token string `json:"token"`
		}
		rec := env.doH(t, "GET", "captcha", "", "", "", map[string]string{"X-Real-IP": ip})
		dataAs(t, "captcha", rec.expectOK(t, "captcha"), &d)
		code = mustScalarString(t, env.db, "SELECT code FROM captcha_codes WHERE token = ?", d.Token)
		return d.Token, code
	}

	t.Run("send_code", func(t *testing.T) {
		ct, cc := captcha(t, "10.0.0.2")
		env.do(t, "POST", "send_code", "", `{}`, "").expectErr(t, "send_code", http.StatusBadRequest, 1)
		var d struct {
			ExpiresIn int `json:"expires_in"`
		}
		body := `{"email":"live-new@example.com","purpose":"register","captcha_token":"` + ct + `","captcha_code":"` + cc + `"}`
		dataAs(t, "send_code", env.do(t, "POST", "send_code", "", body, "").expectOK(t, "send_code"), &d)
		if d.ExpiresIn != 300 || env.sender.to != "live-new@example.com" || len(env.sender.code) != 6 {
			t.Fatalf("send_code: expires=%d sent=%+v", d.ExpiresIn, env.sender)
		}
		// The code really landed in MySQL and ActiveEmailCode can find it.
		if n := mustScalarInt(t, env.db,
			"SELECT COUNT(*) FROM email_codes WHERE email='live-new@example.com' AND code=?", env.sender.code); n != 1 {
			t.Fatalf("email_codes rows = %d", n)
		}
	})

	t.Run("register", func(t *testing.T) {
		code := env.sender.code
		var d struct {
			Token string `json:"token"`
			User  struct {
				ID            int64    `json:"id"`
				Username      string   `json:"username"`
				EmailVerified int      `json:"email_verified"`
				CreatedAt     string   `json:"created_at"`
				Tags          []string `json:"tags"`
			} `json:"user"`
		}
		body := `{"username":"newbie","password":"secret123","email":"live-new@example.com","code":"` + code + `"}`
		dataAs(t, "register", env.do(t, "POST", "register", "", body, "").expectOK(t, "register"), &d)
		if len(d.Token) != 64 || d.User.Username != "newbie" || d.User.EmailVerified != 1 {
			t.Fatalf("register: %+v", d)
		}
		if d.User.CreatedAt == "" || d.User.Tags == nil {
			t.Fatalf("register user fields: %+v", d.User)
		}
		// Wrong code for a duplicate username: the business error comes from MySQL.
		env.do(t, "POST", "register", "",
			`{"username":"newbie","password":"secret123","email":"other-new@example.com","code":"000000"}`, "").
			expectErr(t, "register", http.StatusBadRequest, 1)
	})

	t.Run("user_me_and_logout", func(t *testing.T) {
		var me struct {
			ID        int64  `json:"id"`
			Username  string `json:"username"`
			CreatedAt string `json:"created_at"`
		}
		dataAs(t, "user_me", env.do(t, "GET", "user_me", "", "", env.userToken).expectOK(t, "user_me"), &me)
		if me.ID != 2 || me.Username != "alice" || me.CreatedAt == "" {
			t.Fatalf("user_me: %+v", me)
		}
		// Logout only reads the body token, matching api.php.
		env.doH(t, "POST", "logout", "", `{}`, "", map[string]string{"Authorization": "Bearer " + env.bobToken}).
			expectOK(t, "logout")
		env.do(t, "GET", "user_me", "", "", env.bobToken).expectOK(t, "user_me after header-only logout")
		env.do(t, "POST", "logout", "", `{"token":"`+env.bobToken+`"}`, "").expectOK(t, "logout")
		env.do(t, "GET", "user_me", "", "", env.bobToken).expectErr(t, "user_me after logout", http.StatusUnauthorized, 401)
	})

	t.Run("user_update", func(t *testing.T) {
		var d struct {
			Nickname string   `json:"nickname"`
			Bio      string   `json:"bio"`
			Tags     []string `json:"tags"`
		}
		body := `{"nickname":"  Alice X  ","bio":"hi","avatar":"https://img.example/a.png"}`
		dataAs(t, "user_update", env.do(t, "POST", "user_update", "", body, env.userToken).expectOK(t, "user_update"), &d)
		if d.Nickname != "Alice X" || d.Bio != "hi" || d.Tags == nil {
			t.Fatalf("user_update: %+v", d)
		}
		if got := mustScalarString(t, env.db, "SELECT nickname FROM users WHERE id=2"); got != "Alice X" {
			t.Fatalf("users.nickname = %q", got)
		}
		env.do(t, "POST", "user_update", "", `{}`, env.userToken).expectErr(t, "user_update", http.StatusBadRequest, 1)
	})

	t.Run("user_password", func(t *testing.T) {
		body := `{"old_password":"secret123","new_password":"newsecret1"}`
		env.do(t, "POST", "user_password", "", body, env.userToken).expectOK(t, "user_password")
		// The new hash really works for a fresh login and the old one does not.
		env.do(t, "POST", "login", "", `{"username":"alice","password":"newsecret1"}`, "").expectOK(t, "login new password")
		env.do(t, "POST", "login", "", `{"username":"alice","password":"secret123"}`, "").
			expectErr(t, "login old password", http.StatusBadRequest, 1)
		env.do(t, "POST", "user_password", "", `{"old_password":"secret123","new_password":"x123456"}`, env.userToken).
			expectErr(t, "user_password wrong old", http.StatusBadRequest, 1)
	})

	t.Run("email_verify_send_and_verify", func(t *testing.T) {
		ct, cc := captcha(t, "10.0.0.3")
		body := `{"email":"alice@example.com","captcha_token":"` + ct + `","captcha_code":"` + cc + `"}`
		var sent struct {
			OK        bool   `json:"ok"`
			Email     string `json:"email"`
			ExpiresIn int    `json:"expires_in"`
		}
		dataAs(t, "email_verify_send", env.do(t, "POST", "email_verify_send", "", body, env.userToken).
			expectOK(t, "email_verify_send"), &sent)
		if !sent.OK || sent.Email != "alice@example.com" || sent.ExpiresIn != 300 || len(env.sender.code) != 6 {
			t.Fatalf("email_verify_send: %+v sender=%+v", sent, env.sender)
		}
		var d struct {
			User struct {
				ID    int64  `json:"id"`
				Email string `json:"email"`
			} `json:"user"`
		}
		dataAs(t, "email_verify", env.do(t, "POST", "email_verify", "",
			`{"email":"alice@example.com","code":"`+env.sender.code+`"}`, env.userToken).expectOK(t, "email_verify"), &d)
		if d.User.ID != 2 || d.User.Email != "alice@example.com" {
			t.Fatalf("email_verify: %+v", d)
		}
		env.do(t, "POST", "email_verify", "", `{"email":"alice@example.com","code":"000000"}`, env.userToken).
			expectErr(t, "email_verify bad code", http.StatusBadRequest, 1)
	})

	t.Run("user_profile", func(t *testing.T) {
		var d struct {
			ID           int64    `json:"id"`
			Nickname     string   `json:"nickname"`
			MessageCount int      `json:"message_count"`
			Tags         []string `json:"tags"`
			IsMe         int      `json:"is_me"`
		}
		dataAs(t, "user_profile", env.do(t, "GET", "user_profile", "user_id=1", "", env.userToken).expectOK(t, "user_profile"), &d)
		if d.ID != 1 || d.Nickname != "Admin" || d.MessageCount == 0 || d.Tags[0] != "官方" || d.IsMe != 0 {
			t.Fatalf("user_profile: %+v", d)
		}
		env.do(t, "GET", "user_profile", "user_id=9999", "", "").expectErr(t, "user_profile", http.StatusBadRequest, 1)
	})

	// Runs last: it logs alice out of every device, so earlier subtests keep
	// using env.userToken. The fixture already seeded alice + a reset code.
	t.Run("reset_password", func(t *testing.T) {
		env.do(t, "POST", "reset_password", "",
			`{"email":"alice@example.com","code":"000000","new_password":"resetpass1"}`, "").
			expectErr(t, "reset_password bad code", http.StatusBadRequest, 1)
		// The wrong-attempt counter is written outside the reset transaction and
		// must be committed even though the request failed.
		if n := mustScalarInt(t, env.db,
			"SELECT tries FROM email_codes WHERE email='alice@example.com' AND purpose='reset'"); n != 1 {
			t.Fatalf("tries after one wrong code = %d, want 1", n)
		}
		data := env.do(t, "POST", "reset_password", "",
			`{"email":"alice@example.com","code":"654321","new_password":"resetpass1"}`, "").expectOK(t, "reset_password")
		if string(data) != "null" {
			t.Fatalf("reset_password data = %s, want null", data)
		}
		if n := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM sessions WHERE user_id=2"); n != 0 {
			t.Fatalf("sessions after reset = %d, want 0", n)
		}
		if n := mustScalarInt(t, env.db, "SELECT COUNT(*) FROM users WHERE id=2 AND token IS NULL"); n != 1 {
			t.Fatalf("users.token not cleared: %d", n)
		}
		if n := mustScalarInt(t, env.db,
			"SELECT COUNT(*) FROM email_codes WHERE email='alice@example.com' AND purpose='reset' AND used=1"); n != 1 {
			t.Fatalf("reset code not marked used: %d", n)
		}
		env.do(t, "GET", "user_me", "", "", env.userToken).expectErr(t, "user_me after reset", http.StatusUnauthorized, 401)
		env.do(t, "POST", "login", "", `{"username":"alice","password":"newsecret1"}`, "").
			expectErr(t, "login old password after reset", http.StatusBadRequest, 1)
		var d struct {
			Token string `json:"token"`
		}
		dataAs(t, "login", env.do(t, "POST", "login", "", `{"username":"alice","password":"resetpass1"}`, "").
			expectOK(t, "login new password after reset"), &d)
		if len(d.Token) != 64 {
			t.Fatalf("new login token length %d", len(d.Token))
		}
	})
}
