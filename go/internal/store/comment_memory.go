package store

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"
)

var _ CommentStore = (*Memory)(nil)

// memoryComment keeps the wall-clock submit time for the 60s rate limit next to
// the contract-format created_at string.
type memoryComment struct {
	Comment
	at time.Time
}

// AddComment seeds a comment (fixtures/tests). CreatedAt is parsed into the
// rate-limit clock when set, so a test can seed an old comment.
func (m *Memory) AddComment(c Comment) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextComment++
	c.ID = m.nextComment
	return m.addCommentLocked(c, parseCommentTime(c.CreatedAt))
}

func parseCommentTime(s string) time.Time {
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local); err == nil {
		return t
	}
	return time.Now()
}

func (m *Memory) addCommentLocked(c Comment, at time.Time) int64 {
	if c.CreatedAt == "" {
		c.CreatedAt = nowString()
	}
	m.comments = append(m.comments, memoryComment{Comment: c, at: at})
	return c.ID
}

// fillCommentUser mirrors user_brief()'s nickname fallback and avatar.
func (m *Memory) fillCommentUser(c *Comment) {
	if u := m.users[c.UserID]; u != nil {
		c.Nickname = u.Nickname
		if c.Nickname == "" {
			c.Nickname = u.Username
		}
		c.Avatar = u.Avatar
	}
}

func (m *Memory) ListComments(_ context.Context, appID int64, page, size int) ([]Comment, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var all []Comment
	for i := range m.comments {
		c := m.comments[i]
		if c.AppID != appID || c.IsDeleted != 0 {
			continue
		}
		out := c.Comment
		m.fillCommentUser(&out)
		all = append(all, out)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	total := int64(len(all))
	return commentPage(all, page, size), total, nil
}

func commentPage(all []Comment, page, size int) []Comment {
	start := (page - 1) * size
	if start >= len(all) {
		return []Comment{}
	}
	end := start + size
	if end > len(all) {
		end = len(all)
	}
	return all[start:end]
}

func (m *Memory) AvgRating(_ context.Context, appID int64) (float64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var sum float64
	var n int
	for _, c := range m.comments {
		if c.AppID == appID && c.IsDeleted == 0 && c.Rating != nil {
			sum += float64(*c.Rating)
			n++
		}
	}
	if n == 0 {
		return 0, nil
	}
	return math.Round(sum/float64(n)*10) / 10, nil
}

func (m *Memory) MyComment(_ context.Context, appID, userID int64) (*Comment, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := len(m.comments) - 1; i >= 0; i-- {
		c := m.comments[i]
		if c.AppID == appID && c.UserID == userID && c.IsDeleted == 0 {
			out := c.Comment
			m.fillCommentUser(&out)
			return &out, nil
		}
	}
	return nil, nil
}

func (m *Memory) UpsertComment(_ context.Context, appID, userID int64, content string, rating *int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.comments {
		c := &m.comments[i]
		if c.AppID != appID || c.UserID != userID {
			continue
		}
		c.Content = content
		c.Rating = rating
		c.IsDeleted = 0
		c.CreatedAt = nowString()
		c.at = time.Now()
		return c.ID, nil
	}
	m.nextComment++
	id := m.nextComment
	m.addCommentLocked(Comment{ID: id, AppID: appID, UserID: userID, Content: content, Rating: rating}, time.Now())
	return id, nil
}

func (m *Memory) CountRecentComments(_ context.Context, userID int64, seconds int) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cutoff := time.Now().Add(-time.Duration(seconds) * time.Second)
	n := 0
	for _, c := range m.comments {
		if c.UserID == userID && c.at.After(cutoff) {
			n++
		}
	}
	return n, nil
}

func (m *Memory) CommentOwner(_ context.Context, id int64) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, c := range m.comments {
		if c.ID == id {
			return c.UserID, nil
		}
	}
	return 0, ErrCommentNotFound
}

func (m *Memory) DeleteComment(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.comments {
		if m.comments[i].ID == id {
			m.comments[i].IsDeleted = 1
			return nil
		}
	}
	return nil
}

func (m *Memory) ListAdminComments(_ context.Context, appID int64, keyword string, page, size int) ([]Comment, int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	kw := strings.ToLower(keyword)
	var all []Comment
	for i := range m.comments {
		c := m.comments[i].Comment
		if appID > 0 && c.AppID != appID {
			continue
		}
		m.fillCommentUser(&c)
		if a, ok := m.appByID(c.AppID); ok {
			c.AppName = a.Name
		}
		if kw != "" {
			username := ""
			if u := m.users[c.UserID]; u != nil {
				username = u.Username
			}
			if !strings.Contains(strings.ToLower(c.Content), kw) &&
				!strings.Contains(strings.ToLower(c.Nickname), kw) &&
				!strings.Contains(strings.ToLower(username), kw) {
				continue
			}
		}
		all = append(all, c)
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID > all[j].ID })
	total := int64(len(all))
	return commentPage(all, page, size), total, nil
}
