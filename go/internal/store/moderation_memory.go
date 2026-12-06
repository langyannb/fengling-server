package store

import (
	"context"
	"errors"
	"sort"
	"strings"
)

var _ AdminContentStore = (*Memory)(nil)

func (m *Memory) ListCrashReports(_ context.Context, limit int) ([]CrashReport, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []CrashReport{}
	for i := len(m.crashReports) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, m.crashReports[i])
	}
	return out, nil
}

func (m *Memory) ListHarmReports(_ context.Context, limit int) ([]HarmReport, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rows := make([]HarmReport, 0, len(m.harmReports))
	for _, h := range m.harmReports {
		rows = append(rows, h.HarmReport)
	}
	// status ASC, id DESC.
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Status != rows[j].Status {
			return rows[i].Status < rows[j].Status
		}
		return rows[i].ID > rows[j].ID
	})
	if len(rows) > limit {
		rows = rows[:limit]
	}
	return rows, nil
}

func (m *Memory) DeleteHarmReport(_ context.Context, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, h := range m.harmReports {
		if h.ID == id {
			m.harmReports = append(m.harmReports[:i], m.harmReports[i+1:]...)
			return nil
		}
	}
	return nil
}

func (m *Memory) SetHarmReportStatus(_ context.Context, id, status int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.harmReports {
		if m.harmReports[i].ID == id {
			m.harmReports[i].Status = status
			return nil
		}
	}
	return nil
}

func (m *Memory) ListVideoRows(_ context.Context) ([]VideoRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []VideoRow{}
	for _, msg := range m.groupMessages {
		if msg.Video == "" {
			continue
		}
		out = append(out, VideoRow{
			Table: "social_messages", ID: msg.ID, Video: msg.Video,
			Size: msg.VideoSize, CreatedAt: msg.CreatedAt,
		})
	}
	for _, msg := range m.pmMessages {
		if msg.Video == "" {
			continue
		}
		out = append(out, VideoRow{
			Table: "social_pm_messages", ID: msg.ID, Video: msg.Video,
			Size: msg.VideoSize, CreatedAt: msg.CreatedAt,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt < out[j].CreatedAt
		}
		if out[i].Table != out[j].Table {
			return out[i].Table < out[j].Table
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (m *Memory) ClearVideo(_ context.Context, table string, id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	switch table {
	case "social_messages":
		for i := range m.groupMessages {
			if m.groupMessages[i].ID == id {
				m.groupMessages[i].Video = ""
				m.groupMessages[i].Content = appendVideoCleared(m.groupMessages[i].Content)
				return nil
			}
		}
	case "social_pm_messages":
		for i := range m.pmMessages {
			if m.pmMessages[i].ID == id {
				m.pmMessages[i].Video = ""
				m.pmMessages[i].Content = appendVideoCleared(m.pmMessages[i].Content)
				return nil
			}
		}
	default:
		return errors.New("store: unknown video table")
	}
	return nil
}

func appendVideoCleared(content string) string {
	const marker = "[视频已清理]"
	if strings.HasSuffix(content, marker) {
		return content
	}
	return content + marker
}

func (m *Memory) CountCleanedVideos(_ context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for _, msg := range m.groupMessages {
		if msg.Video == "" && strings.Contains(msg.Content, "[视频已清理]") {
			n++
		}
	}
	for _, msg := range m.pmMessages {
		if msg.Video == "" && strings.Contains(msg.Content, "[视频已清理]") {
			n++
		}
	}
	return n, nil
}
