package store

import (
	"context"
	"database/sql"
	"errors"
)

var _ PlayerStore = (*MySQL)(nil)

const playerCacheColumns = "qiu_id, COALESCE(username, ''), COALESCE(avatar, ''), COALESCE(rank_no, 0), " +
	"COALESCE(rank_text, ''), COALESCE(level, ''), COALESCE(max_level, ''), " +
	"COALESCE(record_json, ''), COALESCE(raw_json, ''), updated_at, UNIX_TIMESTAMP(updated_at)"

func scanPlayerCache(row *sql.Row) (*PlayerCache, error) {
	var p PlayerCache
	err := row.Scan(&p.QiuID, &p.Username, &p.Avatar, &p.Rank, &p.RankText,
		&p.Level, &p.MaxLevel, &p.RecordJSON, &p.RawJSON, &p.UpdatedAt, &p.UpdatedUnix)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (m *MySQL) FindPlayerCache(ctx context.Context, query string) (*PlayerCache, error) {
	row := m.db.QueryRowContext(ctx,
		"SELECT "+playerCacheColumns+" FROM player_cache WHERE qiu_id = ? LIMIT 1", query)
	if p, err := scanPlayerCache(row); !errors.Is(err, ErrNotFound) {
		return p, err
	}
	row = m.db.QueryRowContext(ctx,
		"SELECT "+playerCacheColumns+" FROM player_cache WHERE rank_text = ? LIMIT 1", query)
	if p, err := scanPlayerCache(row); !errors.Is(err, ErrNotFound) {
		return p, err
	}
	row = m.db.QueryRowContext(ctx,
		"SELECT "+playerCacheColumns+" FROM player_cache WHERE username = ? ORDER BY updated_at DESC LIMIT 1", query)
	return scanPlayerCache(row)
}

func (m *MySQL) GetPlayerCache(ctx context.Context, qiuID string) (*PlayerCache, error) {
	row := m.db.QueryRowContext(ctx,
		"SELECT "+playerCacheColumns+" FROM player_cache WHERE qiu_id = ? LIMIT 1", qiuID)
	return scanPlayerCache(row)
}

func (m *MySQL) UpsertPlayerCache(ctx context.Context, p PlayerCache) error {
	_, err := m.db.ExecContext(ctx,
		`INSERT INTO player_cache
		   (qiu_id, username, avatar, rank_no, rank_text, level, max_level, record_json, raw_json, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())
		 ON DUPLICATE KEY UPDATE
		   username = VALUES(username), avatar = VALUES(avatar), rank_no = VALUES(rank_no),
		   rank_text = VALUES(rank_text), level = VALUES(level), max_level = VALUES(max_level),
		   record_json = VALUES(record_json), raw_json = VALUES(raw_json), updated_at = NOW()`,
		p.QiuID, p.Username, p.Avatar, p.Rank, p.RankText, p.Level, p.MaxLevel, p.RecordJSON, p.RawJSON)
	return err
}

func (m *MySQL) DeletePlayerCache(ctx context.Context, qiuID string) error {
	_, err := m.db.ExecContext(ctx, "DELETE FROM player_cache WHERE qiu_id = ?", qiuID)
	return err
}
