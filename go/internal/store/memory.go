package store

import (
	"context"
	"strings"
	"sync"
	"time"
)

// Memory is a small in-memory Store used by tests and FENGLING_STORE=memory.
// It is not meant for production: one process, no persistence.
type Memory struct {
	mu       sync.Mutex
	nextUser int64
	nextCode int64
	users    map[int64]*User
	sessions map[string]int64 // token -> user id
	emails   []EmailCode
	captchas map[string]memoryCaptcha
	notifs   int

	// content domain
	nextCategory    int64
	nextApp         int64
	nextLink        int64
	nextBanner      int64
	nextContributor int64
	categories      []Category
	apps            []App
	panLinks        []PanLink
	clicks          []memoryClick
	banners         []Banner
	settings        map[string]string
	contributors    []Contributor
	nextCrash       int64
	nextHarm        int64
	crashReports    []CrashReport
	harmReports     []memoryHarm
	nextComment     int64
	comments        []memoryComment
	playerCache     map[string]*PlayerCache

	// profile / social relations (read-only fixtures)
	messages []memoryMessage
	convs    map[[2]int64]int64
	mutes    []memoryMute

	// group chat
	nextGroup       int64
	nextGroupMember int64
	nextGroupMsg    int64
	groups          []Group
	groupMembers    []memoryGroupMember
	groupMessages   []Message
	groupReads      map[string]int64
	groupMutes      map[string]bool
	clientMsgs      map[string]SentMessage
	pmClientMsgs    map[string]SentPM
	nextConv        int64
	convData        map[int64]PMConversation
	nextPM          int64
	pmMessages      []PMMessage
	pmReads         map[string]int64
	notifRows       []Notification
	nextNotif       int64

	nextLotteryPrize int64
	nextLotteryCode  int64
	nextLotteryDraw  int64
	lotteryPrizes    []LotteryPrize
	lotteryCodes     []LotteryCode
	lotteryDraws     []LotteryDraw
	lotteryUsers     map[int64]*LotteryUser
}

type memoryGroupMember struct {
	seq      int64
	groupID  int64
	userID   int64
	role     string
	joinedAt string
}

type memoryMessage struct {
	userID   int64
	groupID  int64
	recalled bool
}

type memoryMute struct {
	userID int64
	MuteState
}

type memoryClick struct {
	linkID    int64
	createdAt time.Time
}

type memoryHarm struct {
	HarmReport
	createdAt time.Time
}

type memoryCaptcha struct {
	code      string
	used      bool
	expiresAt time.Time
}

// NewMemory returns an empty memory store.
func NewMemory() *Memory {
	return &Memory{
		users:        make(map[int64]*User),
		sessions:     make(map[string]int64),
		captchas:     make(map[string]memoryCaptcha),
		settings:     make(map[string]string),
		playerCache:  make(map[string]*PlayerCache),
		convs:        make(map[[2]int64]int64),
		groupReads:   make(map[string]int64),
		groupMutes:   make(map[string]bool),
		clientMsgs:   make(map[string]SentMessage),
		pmClientMsgs: make(map[string]SentPM),
		convData:     make(map[int64]PMConversation),
		pmReads:      make(map[string]int64),
		lotteryUsers: make(map[int64]*LotteryUser),
	}
}

// Notifications counts pushed notifications; handy for assertions.
func (m *Memory) Notifications() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.notifs
}

func (m *Memory) clone(u *User) *User {
	if u == nil {
		return nil
	}
	c := *u
	return &c
}

func (m *Memory) FindUserByLogin(_ context.Context, login string) (*User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.Username == login || (u.Email != "" && u.Email == login) {
			return m.clone(u), nil
		}
	}
	return nil, ErrNotFound
}

func (m *Memory) FindUserByToken(_ context.Context, token string) (*User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id, ok := m.sessions[token]; ok {
		if u := m.users[id]; u != nil && u.IsActive == 1 {
			return m.clone(u), nil
		}
	}
	if id, ok := m.sessions["users.token:"+token]; ok {
		if u := m.users[id]; u != nil && u.IsActive == 1 {
			return m.clone(u), nil
		}
	}
	return nil, ErrNotFound
}

func (m *Memory) FindUserByID(_ context.Context, id int64) (*User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if u, ok := m.users[id]; ok {
		return m.clone(u), nil
	}
	return nil, ErrNotFound
}

func (m *Memory) CreateUser(_ context.Context, u NewUser) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextUser++
	id := m.nextUser
	m.users[id] = &User{
		ID:            id,
		Username:      u.Username,
		PasswordHash:  u.PasswordHash,
		Nickname:      u.Nickname,
		Email:         u.Email,
		EmailVerified: u.EmailVerified,
		Avatar:        u.Avatar,
		Bio:           u.Bio,
		Role:          u.Role,
		IsActive:      u.IsActive,
		CreatedAt:     time.Now().Format("2006-01-02 15:04:05"),
		Tags:          u.Tags,
	}
	return id, nil
}

func (m *Memory) UpdateUserToken(_ context.Context, id int64, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.users[id]; !ok {
		return ErrNotFound
	}
	// Track the legacy users.token fallback under a namespaced key.
	for k, v := range m.sessions {
		if strings.HasPrefix(k, "users.token:") && v == id {
			delete(m.sessions, k)
		}
	}
	if token != "" {
		m.sessions["users.token:"+token] = id
	}
	return nil
}

func (m *Memory) ResetUserPassword(_ context.Context, userID int64, passwordHash string, codeID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[userID]
	if !ok {
		return ErrNotFound
	}
	var code *EmailCode
	for i := range m.emails {
		if m.emails[i].ID == codeID {
			code = &m.emails[i]
			break
		}
	}
	// Same guard as the conditional UPDATE in MySQL: nothing is consumed unless
	// the code is still unused and unexpired.
	if code == nil || code.Used != 0 || !code.ExpiresAt.After(time.Now()) {
		return ErrNotFound
	}
	code.Used = 1
	u.PasswordHash = passwordHash
	// Sessions and the users.token fallback share this map; both are keyed by
	// token, so dropping every entry that points at the user covers both.
	for k, v := range m.sessions {
		if v == userID {
			delete(m.sessions, k)
		}
	}
	return nil
}

func (m *Memory) CreateSession(_ context.Context, userID int64, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[token] = userID
	return nil
}

func (m *Memory) DeleteSessionByToken(_ context.Context, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, token)
	return nil
}

func (m *Memory) ClearUserTokenIfMatch(_ context.Context, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, "users.token:"+token)
	return nil
}

func (m *Memory) PushNotification(_ context.Context, userID int64, title, content, typ string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextNotif++
	m.notifs++
	m.notifRows = append(m.notifRows, Notification{
		ID: m.nextNotif, UserID: userID, Title: title, Content: content,
		Type: typ, CreatedAt: nowString(),
	})
	return nil
}

// NotificationRows returns pushed/merged notifications for assertions.
func (m *Memory) NotificationRows() []Notification {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Notification, len(m.notifRows))
	copy(out, m.notifRows)
	return out
}

func (m *Memory) EmailExists(_ context.Context, email string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.Email != "" && strings.EqualFold(u.Email, email) {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) UsernameExists(_ context.Context, username string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, u := range m.users {
		if u.Username == username {
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) LastEmailCodeAt(_ context.Context, email, purpose string) (time.Time, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var last time.Time
	found := false
	for _, c := range m.emails {
		if c.Email == email && c.Purpose == purpose && (!found || c.CreatedAt.After(last)) {
			last, found = c.CreatedAt, true
		}
	}
	return last, found, nil
}

func (m *Memory) CountEmailCodesSince(_ context.Context, email, purpose string, since time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, c := range m.emails {
		if c.Email == email && c.Purpose == purpose && c.CreatedAt.After(since) {
			n++
		}
	}
	return n, nil
}

func (m *Memory) CountEmailCodeTriesSince(_ context.Context, email, purpose string, since time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, c := range m.emails {
		if c.Email == email && c.Purpose == purpose && c.CreatedAt.After(since) {
			n += c.Tries
		}
	}
	return n, nil
}

func (m *Memory) CountEmailCodesByIPSince(_ context.Context, ip string, since time.Time) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, c := range m.emails {
		if c.IP == ip && c.CreatedAt.After(since) {
			n++
		}
	}
	return n, nil
}

func (m *Memory) InsertEmailCode(_ context.Context, c EmailCode) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextCode++
	c.ID = m.nextCode
	c.CreatedAt = time.Now()
	m.emails = append(m.emails, c)
	return nil
}

func (m *Memory) ActiveEmailCode(_ context.Context, email, purpose string) (*EmailCode, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var best *EmailCode
	for i := range m.emails {
		c := &m.emails[i]
		if c.Email == email && c.Purpose == purpose && c.Used == 0 && c.ExpiresAt.After(time.Now()) {
			if best == nil || c.ID > best.ID {
				best = c
			}
		}
	}
	if best == nil {
		return nil, ErrNotFound
	}
	c := *best
	return &c, nil
}

func (m *Memory) IncrementEmailCodeTries(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.emails {
		if m.emails[i].ID == id {
			m.emails[i].Tries++
			return nil
		}
	}
	return ErrNotFound
}

func (m *Memory) MarkEmailCodeUsed(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.emails {
		if m.emails[i].ID == id {
			m.emails[i].Used = 1
			return nil
		}
	}
	return ErrNotFound
}

func (m *Memory) InsertCaptcha(_ context.Context, token, code, _ string, expiresAt time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.captchas[token] = memoryCaptcha{code: code, expiresAt: expiresAt}
	return nil
}

func (m *Memory) ConsumeCaptcha(_ context.Context, token, code string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.captchas[token]
	if !ok || c.used || c.expiresAt.Before(time.Now()) {
		return false, nil
	}
	c.used = true
	m.captchas[token] = c
	return strings.EqualFold(strings.TrimSpace(code), c.code), nil
}
