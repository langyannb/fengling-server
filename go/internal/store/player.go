package store

import "context"

// PlayerCache mirrors one player_cache row (primary key qiu_id).
type PlayerCache struct {
	QiuID       string
	Username    string
	Avatar      string
	Rank        int64
	RankText    string
	Level       string
	MaxLevel    string
	RecordJSON  string
	RawJSON     string
	UpdatedAt   string // "YYYY-MM-DD HH:MM:SS" as the API returns it
	UpdatedUnix int64  // epoch seconds, used for the max_age check
}

// PlayerStore is the data access the player_query/report actions need.
type PlayerStore interface {
	// FindPlayerCache resolves qiu_id, then rank_text, then username, in that
	// order, matching player_cache_find().
	FindPlayerCache(ctx context.Context, query string) (*PlayerCache, error)
	GetPlayerCache(ctx context.Context, qiuID string) (*PlayerCache, error)
	UpsertPlayerCache(ctx context.Context, p PlayerCache) error
	DeletePlayerCache(ctx context.Context, qiuID string) error
}
