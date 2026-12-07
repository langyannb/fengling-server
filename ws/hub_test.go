package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func testClient(h *Hub, userID int) *Client {
	c := &Client{
		hub:    h,
		userID: userID,
		send:   make(chan []byte, 4),
		done:   make(chan struct{}),
	}
	if h.byUser[userID] == nil {
		h.byUser[userID] = map[*Client]struct{}{}
	}
	h.byUser[userID][c] = struct{}{}
	h.clients[c] = struct{}{}
	return c
}

func TestSendUser(t *testing.T) {
	h := NewHub(nil, nil)
	a := testClient(h, 1)
	b := testClient(h, 1)
	other := testClient(h, 2)

	h.sendUser(1, []byte("hello"), nil)
	for _, c := range []*Client{a, b} {
		select {
		case got := <-c.send:
			if string(got) != "hello" {
				t.Fatalf("got %q", got)
			}
		default:
			t.Fatal("expected message")
		}
	}
	select {
	case <-other.send:
		t.Fatal("other user should not receive")
	default:
	}
}

func TestSendUserExcept(t *testing.T) {
	h := NewHub(nil, nil)
	a := testClient(h, 1)
	b := testClient(h, 1)
	h.sendUser(1, []byte("x"), a)
	select {
	case <-a.send:
		t.Fatal("sender should be excluded")
	default:
	}
	select {
	case <-b.send:
	default:
		t.Fatal("other connection should receive")
	}
}

func TestPublishPmRecipientOnlyAndDeduped(t *testing.T) {
	h := NewHub(nil, nil)
	a := testClient(h, 1)
	b := testClient(h, 1)
	other := testClient(h, 2)
	msg := PmMsg{ID: 7, ToUser: 1, Content: "hi"}

	h.PublishPm(msg)
	for _, c := range []*Client{a, b} {
		select {
		case got := <-c.send:
			if len(got) == 0 {
				t.Fatal("empty frame")
			}
		default:
			t.Fatal("recipient connection should receive pm")
		}
	}
	select {
	case <-other.send:
		t.Fatal("unrelated user should not receive pm")
	default:
	}

	// Same message id again: the per-connection cursor drops it.
	h.PublishPm(msg)
	for _, c := range []*Client{a, b} {
		select {
		case <-c.send:
			t.Fatal("duplicate pm was delivered")
		default:
		}
	}
}

func TestHandlePublishGuards(t *testing.T) {
	h := NewHub(nil, nil)
	call := func(method, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, "/internal/publish", strings.NewReader(`{"kind":"pm","id":1}`))
		if token != "" {
			req.Header.Set("X-Notify-Token", token)
		}
		rec := httptest.NewRecorder()
		h.HandlePublish("secret")(rec, req)
		return rec
	}
	if rec := call(http.MethodGet, "secret"); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("GET status %d", rec.Code)
	}
	if rec := call(http.MethodPost, "wrong"); rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong token status %d", rec.Code)
	}

	disabled := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/internal/publish", strings.NewReader(`{"kind":"pm","id":1}`))
	h.HandlePublish("")(disabled, req)
	if disabled.Code != http.StatusServiceUnavailable {
		t.Fatalf("disabled status %d", disabled.Code)
	}
}

// fakeHubStore answers only the two recall lookups and counts idempotency
// writes: a recall must never touch ws_client_msgs.
type fakeHubStore struct {
	HubStore
	members     map[int]map[int]bool
	convs       map[int][]int
	saveCalls   int
	lookupCalls int
}

func (s *fakeHubStore) GroupMembers(_ context.Context, groupID int) (map[int]bool, error) {
	return s.members[groupID], nil
}

func (s *fakeHubStore) ConvUsers(_ context.Context, convID int) ([]int, error) {
	return s.convs[convID], nil
}

func (s *fakeHubStore) LookupClientMsg(context.Context, int, string) (*ClientMsg, error) {
	s.lookupCalls++
	return nil, nil
}

func (s *fakeHubStore) SaveClientMsg(context.Context, int, string, ClientMsg) error {
	s.saveCalls++
	return nil
}

// recallOf reads one queued frame and decodes type + data.
func recallOf(t *testing.T, c *Client) RecallEvent {
	t.Helper()
	select {
	case raw := <-c.send:
		var f Frame
		if err := json.Unmarshal(raw, &f); err != nil {
			t.Fatalf("frame: %v", err)
		}
		if f.Type != "recall" {
			t.Fatalf("type = %q, want recall", f.Type)
		}
		var ev RecallEvent
		if err := json.Unmarshal(f.Data, &ev); err != nil {
			t.Fatalf("data: %v", err)
		}
		return ev
	default:
		t.Fatal("expected recall frame")
		return RecallEvent{}
	}
}

func TestPublishRecallGroupMembersOnly(t *testing.T) {
	st := &fakeHubStore{members: map[int]map[int]bool{3: {1: true, 2: true}}}
	h := NewHub(st, nil)
	alice := testClient(h, 1)
	bob := testClient(h, 2)
	outsider := testClient(h, 3)

	if err := h.PublishRecall(context.Background(), RecallEvent{MessageID: 9, GroupID: 3, UserID: 1}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*Client{alice, bob} {
		ev := recallOf(t, c)
		if ev.MessageID != 9 || ev.GroupID != 3 || ev.ConvID != 0 || ev.UserID != 1 {
			t.Fatalf("event = %+v", ev)
		}
	}
	select {
	case raw := <-outsider.send:
		t.Fatalf("non-member received %s", raw)
	default:
	}
	if st.saveCalls != 0 || st.lookupCalls != 0 {
		t.Fatalf("recall touched ws_client_msgs: save=%d lookup=%d", st.saveCalls, st.lookupCalls)
	}
}

func TestPublishRecallPMBothSides(t *testing.T) {
	st := &fakeHubStore{convs: map[int][]int{7: {1, 2}}}
	h := NewHub(st, nil)
	a := testClient(h, 1)
	b := testClient(h, 2)
	outsider := testClient(h, 3)

	if err := h.PublishRecall(context.Background(), RecallEvent{MessageID: 4, ConvID: 7, UserID: 2}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*Client{a, b} {
		ev := recallOf(t, c)
		if ev.MessageID != 4 || ev.ConvID != 7 || ev.GroupID != 0 || ev.UserID != 2 {
			t.Fatalf("event = %+v", ev)
		}
	}
	select {
	case raw := <-outsider.send:
		t.Fatalf("outsider received %s", raw)
	default:
	}
}

func TestHandlePublishRecall(t *testing.T) {
	st := &fakeHubStore{members: map[int]map[int]bool{3: {1: true}}}
	h := NewHub(st, nil)
	member := testClient(h, 1)
	outsider := testClient(h, 2)

	call := func(body string) int {
		req := httptest.NewRequest(http.MethodPost, "/internal/publish", strings.NewReader(body))
		req.Header.Set("X-Notify-Token", "secret")
		rec := httptest.NewRecorder()
		h.HandlePublish("secret")(rec, req)
		return rec.Code
	}
	if code := call(`{"kind":"recall","id":9,"group_id":3,"user_id":1}`); code != http.StatusOK {
		t.Fatalf("status %d", code)
	}
	if ev := recallOf(t, member); ev.MessageID != 9 || ev.GroupID != 3 {
		t.Fatalf("event = %+v", ev)
	}
	select {
	case raw := <-outsider.send:
		t.Fatalf("non-member received %s", raw)
	default:
	}
	if code := call(`{"kind":"recall","id":9}`); code != http.StatusBadRequest {
		t.Fatalf("recall without a room status %d", code)
	}
}
