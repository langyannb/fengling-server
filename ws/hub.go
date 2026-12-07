package main

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 30 * time.Second
	heartbeatSec   = 15
	clientQueueCap = 256
)

type Client struct {
	hub    *Hub
	conn   *websocket.Conn
	userID int
	token  string

	send chan []byte
	done chan struct{}

	cursorMu    sync.Mutex
	pmCursor    int64
	groupCursor int64
	closeOnce   sync.Once
}

// advancePm reports whether id is newer than what this connection already got.
func (c *Client) advancePm(id int64) bool {
	c.cursorMu.Lock()
	defer c.cursorMu.Unlock()
	if id <= c.pmCursor {
		return false
	}
	c.pmCursor = id
	return true
}

func (c *Client) advanceGroup(id int64) bool {
	c.cursorMu.Lock()
	defer c.cursorMu.Unlock()
	if id <= c.groupCursor {
		return false
	}
	c.groupCursor = id
	return true
}

func (c *Client) enqueue(payload []byte) {
	select {
	case <-c.done:
		return
	default:
	}
	select {
	case c.send <- payload:
	default:
		// Slow client: drop it instead of blocking the fanout.
		c.close()
	}
}

func (c *Client) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.conn.Close()
		c.hub.remove(c)
	})
}

// HubStore is the store surface the hub needs; *Store implements it.
type HubStore interface {
	UserID(ctx context.Context, token string) (int, error)
	PmMaxID(ctx context.Context) (int64, error)
	GroupMaxID(ctx context.Context) (int64, error)
	PmByID(ctx context.Context, id int64) (*PmMsg, error)
	GroupByID(ctx context.Context, id int64) (*GroupMsg, error)
	GroupMembers(ctx context.Context, groupID int) (map[int]bool, error)
	ConvUsers(ctx context.Context, convID int) ([]int, error)
	PmPeer(ctx context.Context, convID, me int) (int, error)
	IsMuted(ctx context.Context, userID, groupID int) bool
	SetPmRead(ctx context.Context, userID, convID int, lastID int64) error
	SetGroupRead(ctx context.Context, userID, groupID int, lastID int64) error
	LookupClientMsg(ctx context.Context, userID int, clientMsgID string) (*ClientMsg, error)
	SaveClientMsg(ctx context.Context, userID int, clientMsgID string, m ClientMsg) error
}

type Hub struct {
	store HubStore
	gw    *Gateway

	mu      sync.RWMutex
	clients map[*Client]struct{}
	byUser  map[int]map[*Client]struct{}
}

func NewHub(store HubStore, gw *Gateway) *Hub {
	return &Hub{
		store:   store,
		gw:      gw,
		clients: map[*Client]struct{}{},
		byUser:  map[int]map[*Client]struct{}{},
	}
}

func (h *Hub) add(c *Client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	if h.byUser[c.userID] == nil {
		h.byUser[c.userID] = map[*Client]struct{}{}
	}
	h.byUser[c.userID][c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) remove(c *Client) {
	h.mu.Lock()
	delete(h.clients, c)
	if set := h.byUser[c.userID]; set != nil {
		delete(set, c)
		if len(set) == 0 {
			delete(h.byUser, c.userID)
		}
	}
	h.mu.Unlock()
}

func (h *Hub) snapshot() []*Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]*Client, 0, len(h.clients))
	for c := range h.clients {
		out = append(out, c)
	}
	return out
}

func (h *Hub) userClients(userID int) []*Client {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]*Client, 0, len(h.byUser[userID]))
	for c := range h.byUser[userID] {
		out = append(out, c)
	}
	return out
}

func (h *Hub) sendUser(userID int, payload []byte, except *Client) {
	for _, c := range h.userClients(userID) {
		if c != except {
			c.enqueue(payload)
		}
	}
}

func (h *Hub) sendGroup(groupID int, payload []byte, exceptUser int) {
	members, err := h.store.GroupMembers(context.Background(), groupID)
	if err != nil {
		log.Printf("group members %d: %v", groupID, err)
		return
	}
	h.mu.RLock()
	clients := make([]*Client, 0)
	for c := range h.clients {
		if c.userID != exceptUser && members[c.userID] {
			clients = append(clients, c)
		}
	}
	h.mu.RUnlock()
	for _, c := range clients {
		c.enqueue(payload)
	}
}

func (h *Hub) ServeWS(w http.ResponseWriter, r *http.Request) {
	token := bearer(r)
	if token == "" {
		token = r.URL.Query().Get("token")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	userID, err := h.store.UserID(ctx, token)
	if err != nil {
		http.Error(w, `{"type":"error","code":401,"msg":"登录已失效"}`, http.StatusUnauthorized)
		return
	}
	pmCursor := parseInt64(r.URL.Query().Get("pm_id"))
	groupCursor := parseInt64(r.URL.Query().Get("group_id"))
	if pmCursor <= 0 {
		pmCursor, _ = h.store.PmMaxID(ctx)
	}
	if groupCursor <= 0 {
		groupCursor, _ = h.store.GroupMaxID(ctx)
	}

	upgrader := websocket.Upgrader{
		ReadBufferSize:  4096,
		WriteBufferSize: 4096,
		CheckOrigin:     func(*http.Request) bool { return true },
	}
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade: %v", err)
		return
	}
	c := &Client{
		hub:         h,
		conn:        conn,
		userID:      userID,
		token:       token,
		send:        make(chan []byte, clientQueueCap),
		done:        make(chan struct{}),
		pmCursor:    pmCursor,
		groupCursor: groupCursor,
	}
	h.add(c)
	c.enqueue(frame("hello", HelloData{
		UserID:       userID,
		ServerTime:   nowUnix(),
		HeartbeatSec: heartbeatSec,
		Cursor:       Cursor{PmID: pmCursor, GroupID: groupCursor},
		Features:     []string{"send_ack", "read", "typing", "recall"},
	}))
	go c.writePump()
	c.readPump()
}

func (h *Hub) handleFrame(c *Client, raw []byte) {
	var f Frame
	if err := json.Unmarshal(raw, &f); err != nil {
		c.enqueue(errorFrame(400, "帧不是 JSON"))
		return
	}
	switch f.Type {
	case "send":
		var s SendData
		if err := json.Unmarshal(f.Data, &s); err != nil {
			c.enqueue(errorFrame(400, "send 参数错误"))
			return
		}
		if err := s.validate(); err != nil {
			c.enqueue(errorFrame(400, err.Error()))
			return
		}
		go h.forwardSend(c, s)
	case "read":
		var d ReadData
		if err := json.Unmarshal(f.Data, &d); err != nil {
			c.enqueue(errorFrame(400, "read 参数错误"))
			return
		}
		go h.handleRead(c, d)
	case "typing":
		var d TypingData
		if err := json.Unmarshal(f.Data, &d); err != nil {
			return
		}
		h.handleTyping(c, d)
	case "ping":
		c.enqueue(frame("pong", map[string]any{"t": nowUnix()}))
	}
}

func (h *Hub) forwardSend(c *Client, s SendData) {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	// 先查幂等映射: 客户端超时重试时直接返回上一次的消息 id。
	if existing, err := h.store.LookupClientMsg(ctx, c.userID, s.ClientMsgID); err == nil && existing != nil {
		c.enqueue(frame("ack", AckData{
			ClientMsgID: s.ClientMsgID,
			ID:          existing.MsgID,
			ConvID:      existing.ConvID,
			GroupID:     existing.GroupID,
			CreatedAt:   existing.CreatedAt,
		}))
		return
	}
	var res map[string]any
	var err error
	if s.GroupID > 0 {
		res, err = h.gw.SendGroup(ctx, c.token, s)
	} else {
		res, err = h.gw.SendPM(ctx, c.token, s)
	}
	if err != nil {
		code := 400
		if e, ok := err.(*apiError); ok {
			code = e.Code
		}
		c.enqueue(errorFrame(code, err.Error()))
		return
	}
	ack := AckData{
		ClientMsgID: s.ClientMsgID,
		ID:          int64From(res["id"]),
		ConvID:      intFrom(res["conv_id"]),
		GroupID:     intFrom(res["group_id"]),
		CreatedAt:   stringFrom(res["created_at"]),
	}
	if s.GroupID > 0 {
		ack.GroupID = s.GroupID
	}
	if ack.ID > 0 {
		saveErr := h.store.SaveClientMsg(ctx, c.userID, s.ClientMsgID, ClientMsg{
			MsgID: ack.ID, ConvID: ack.ConvID, GroupID: ack.GroupID, CreatedAt: ack.CreatedAt,
		})
		if saveErr != nil {
			// 并发重试抢先写入了映射：以已存在的映射为准，避免两个 ack 指向不同消息。
			if existing, e := h.store.LookupClientMsg(ctx, c.userID, s.ClientMsgID); e == nil && existing != nil {
				ack.ID = existing.MsgID
				ack.ConvID = existing.ConvID
				ack.GroupID = existing.GroupID
				ack.CreatedAt = existing.CreatedAt
			}
		}
	}
	// The row is committed. Push it now: this is the event-driven replacement
	// for the 500ms poller. HTTP writers use /internal/publish the same way.
	if ack.ID > 0 {
		kind := "pm"
		if s.GroupID > 0 {
			kind = "group"
		}
		go func(kind string, id int64) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := h.PublishByID(ctx, kind, id); err != nil {
				log.Printf("publish %s %d: %v", kind, id, err)
			}
		}(kind, ack.ID)
	}
	log.Printf("send user=%d group=%d pm=%d client=%s ack_id=%d conv=%d",
		c.userID, s.GroupID, s.ToUser, s.ClientMsgID, ack.ID, ack.ConvID)
	c.enqueue(frame("ack", ack))
}

func (h *Hub) handleRead(c *Client, d ReadData) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ev := ReadEvent{UserID: c.userID, LastReadID: d.LastReadID}
	if d.GroupID > 0 {
		if err := h.store.SetGroupRead(ctx, c.userID, d.GroupID, d.LastReadID); err != nil {
			c.enqueue(errorFrame(500, "已读更新失败"))
			return
		}
		ev.GroupID = d.GroupID
		h.sendGroup(d.GroupID, frame("read", ev), c.userID)
		return
	}
	if d.ConvID <= 0 {
		return
	}
	if err := h.store.SetPmRead(ctx, c.userID, d.ConvID, d.LastReadID); err != nil {
		c.enqueue(errorFrame(500, "已读更新失败"))
		return
	}
	ev.ConvID = d.ConvID
	peer, err := h.store.PmPeer(ctx, d.ConvID, c.userID)
	if err == nil {
		h.sendUser(peer, frame("read", ev), c)
	}
}

func (h *Hub) handleTyping(c *Client, d TypingData) {
	ev := TypingEvent{UserID: c.userID}
	if d.GroupID > 0 {
		ev.GroupID = d.GroupID
		h.sendGroup(d.GroupID, frame("typing", ev), c.userID)
		return
	}
	if d.ConvID <= 0 {
		return
	}
	ev.ConvID = d.ConvID
	peer, err := h.store.PmPeer(context.Background(), d.ConvID, c.userID)
	if err == nil {
		h.sendUser(peer, frame("typing", ev), c)
	}
}

var errPublishNotFound = errors.New("message not found")

// PublishPm fans a private message out to the recipient's live connections.
// It never goes to the sender, matching the previous poller and SSE.
func (h *Hub) PublishPm(m PmMsg) {
	payload := frame("pm", m)
	for _, c := range h.snapshot() {
		if c.userID == m.ToUser && c.advancePm(m.ID) {
			c.enqueue(payload)
		}
	}
}

// PublishGroup fans a group message out to current group members. AtMe/AtAll
// and muted are per-recipient, so each connection gets its own payload.
func (h *Hub) PublishGroup(m GroupMsg) {
	members, err := h.store.GroupMembers(context.Background(), m.GroupID)
	if err != nil {
		log.Printf("group members %d: %v", m.GroupID, err)
		return
	}
	for _, c := range h.snapshot() {
		if !members[c.userID] || !c.advanceGroup(m.ID) {
			continue
		}
		out := m
		out.AtMe, out.AtAll = atFor(out.AtUsers, c.userID)
		if h.store.IsMuted(context.Background(), c.userID, m.GroupID) {
			out.Muted = 1
		}
		c.enqueue(frame("group", out))
	}
}

// PublishByID loads one committed row and fans it out. Writers call this (or
// POST /internal/publish) right after their INSERT; there is no polling loop.
func (h *Hub) PublishByID(ctx context.Context, kind string, id int64) error {
	switch kind {
	case "pm":
		m, err := h.store.PmByID(ctx, id)
		if err != nil {
			return err
		}
		if m == nil {
			return errPublishNotFound
		}
		h.PublishPm(*m)
		return nil
	case "group":
		m, err := h.store.GroupByID(ctx, id)
		if err != nil {
			return err
		}
		if m == nil {
			return errPublishNotFound
		}
		h.PublishGroup(*m)
		return nil
	default:
		return errors.New("kind must be pm or group")
	}
}

// PublishRecall fans a recall out to the users allowed to see the message:
// current group members, or both sides of a private conversation. It bypasses
// the per-connection message cursors because a recall is not a new message.
func (h *Hub) PublishRecall(ctx context.Context, ev RecallEvent) error {
	payload := frame("recall", ev)
	switch {
	case ev.GroupID > 0:
		h.sendGroup(ev.GroupID, payload, 0)
	case ev.ConvID > 0:
		users, err := h.store.ConvUsers(ctx, ev.ConvID)
		if err != nil {
			return err
		}
		for _, uid := range users {
			h.sendUser(uid, payload, nil)
		}
	}
	return nil
}

type publishRequest struct {
	Kind    string `json:"kind"`
	ID      int64  `json:"id"`
	GroupID int    `json:"group_id,omitempty"`
	ConvID  int    `json:"conv_id,omitempty"`
	UserID  int    `json:"user_id,omitempty"`
}

// HandlePublish is the internal hook a writer (PHP today, Go later) calls
// after INSERT. Bind it to loopback and keep the shared token out of clients.
func (h *Hub) HandlePublish(notifyToken string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		if notifyToken == "" {
			http.Error(w, `{"error":"publish disabled: FENGLING_WS_NOTIFY_TOKEN is empty"}`, http.StatusServiceUnavailable)
			return
		}
		got := r.Header.Get("X-Notify-Token")
		if subtle.ConstantTimeCompare([]byte(got), []byte(notifyToken)) != 1 {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		var req publishRequest
		if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil || req.ID <= 0 {
			http.Error(w, `{"error":"need kind and positive id"}`, http.StatusBadRequest)
			return
		}
		if req.Kind != "pm" && req.Kind != "group" && req.Kind != "recall" {
			http.Error(w, `{"error":"kind must be pm, group or recall"}`, http.StatusBadRequest)
			return
		}
		if req.Kind == "recall" && req.GroupID <= 0 && req.ConvID <= 0 {
			http.Error(w, `{"error":"recall needs group_id or conv_id"}`, http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		var err error
		if req.Kind == "recall" {
			err = h.PublishRecall(ctx, RecallEvent{MessageID: req.ID, GroupID: req.GroupID, ConvID: req.ConvID, UserID: req.UserID})
		} else {
			err = h.PublishByID(ctx, req.Kind, req.ID)
		}
		if err != nil {
			if errors.Is(err, errPublishNotFound) {
				http.Error(w, `{"error":"message not found"}`, http.StatusNotFound)
				return
			}
			log.Printf("publish %s %d: %v", req.Kind, req.ID, err)
			http.Error(w, `{"error":"publish failed"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}
}

func atFor(raw string, userID int) (int, int) {
	atMe, atAll := 0, 0
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p == "0" {
			atAll = 1
		} else if p != "" {
			if n, err := strconv.Atoi(p); err == nil && n == userID {
				atMe = 1
			}
		}
	}
	return atMe, atAll
}

func (c *Client) readPump() {
	defer c.close()
	c.conn.SetReadLimit(1 << 20)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		c.hub.handleFrame(c, raw)
	}
}

func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.close()
	}()
	for {
		select {
		case payload := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, payload); err != nil {
				return
			}
		case <-c.done:
			return
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(h), "bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func parseInt64(s string) int64 {
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}
