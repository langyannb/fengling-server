package main

import (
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
