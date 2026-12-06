package store

import (
	"context"
	"errors"
	"sort"
)

var _ AdminContentStore = (*MySQL)(nil)

func (m *MySQL) ListCrashReports(ctx context.Context, limit int) ([]CrashReport, error) {
	rows, err := m.db.QueryContext(ctx,
		`SELECT id, COALESCE(device, ''), COALESCE(android_version, ''), COALESCE(app_version, ''),
		        COALESCE(stack, ''), COALESCE(ip, ''), created_at
		   FROM crash_reports ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CrashReport{}
	for rows.Next() {
		var r CrashReport
		if err := rows.Scan(&r.ID, &r.Device, &r.AndroidVersion, &r.AppVersion, &r.Stack, &r.IP, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (m *MySQL) ListHarmReports(ctx context.Context, limit int) ([]HarmReport, error) {
	rows, err := m.db.QueryContext(ctx,
		`SELECT id, COALESCE(app_id, 0), COALESCE(app_name, ''), COALESCE(content, ''),
		        COALESCE(contact, ''), COALESCE(status, 0), COALESCE(ip, ''), created_at
		   FROM harm_reports ORDER BY status ASC, id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HarmReport{}
	for rows.Next() {
		var r HarmReport
		if err := rows.Scan(&r.ID, &r.AppID, &r.AppName, &r.Content, &r.Contact, &r.Status, &r.IP, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (m *MySQL) DeleteHarmReport(ctx context.Context, id int64) error {
	_, err := m.db.ExecContext(ctx, "DELETE FROM harm_reports WHERE id = ?", id)
	return err
}

func (m *MySQL) SetHarmReportStatus(ctx context.Context, id, status int64) error {
	_, err := m.db.ExecContext(ctx, "UPDATE harm_reports SET status = ? WHERE id = ?", status, id)
	return err
}

// videoTables is a fixed allow-list: table names are never taken from a caller.
var videoTables = []string{"social_messages", "social_pm_messages"}

func videoTableOK(table string) bool {
	for _, t := range videoTables {
		if t == table {
			return true
		}
	}
	return false
}

func (m *MySQL) ListVideoRows(ctx context.Context) ([]VideoRow, error) {
	out := []VideoRow{}
	for _, table := range videoTables {
		rows, err := m.db.QueryContext(ctx,
			"SELECT id, video, COALESCE(video_size, 0), created_at FROM `"+table+"`"+
				" WHERE video IS NOT NULL AND video <> '' ORDER BY created_at ASC, id ASC")
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var r VideoRow
			r.Table = table
			if err := rows.Scan(&r.ID, &r.Video, &r.Size, &r.CreatedAt); err != nil {
				rows.Close()
				return nil, err
			}
			out = append(out, r)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, err
		}
	}
	// Global oldest-first order (PHP concatenates the two tables instead).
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

func (m *MySQL) ClearVideo(ctx context.Context, table string, id int64) error {
	if !videoTableOK(table) {
		return errors.New("store: unknown video table")
	}
	_, err := m.db.ExecContext(ctx,
		"UPDATE `"+table+"` SET video = '', content = CONCAT(COALESCE(content, ''), '[视频已清理]') WHERE id = ?", id)
	return err
}

func (m *MySQL) CountCleanedVideos(ctx context.Context) (int, error) {
	total := 0
	for _, table := range videoTables {
		var n int
		err := m.db.QueryRowContext(ctx,
			"SELECT COUNT(*) FROM `"+table+"` WHERE (video IS NULL OR video = '')"+
				" AND content LIKE '%[视频已清理]%'").Scan(&n)
		if err != nil {
			return 0, err
		}
		total += n
	}
	return total, nil
}
