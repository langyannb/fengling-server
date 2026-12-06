package store

import (
	"context"
	"time"
)

var _ PlayerStore = (*Memory)(nil)

func (m *Memory) FindPlayerCache(_ context.Context, query string) (*PlayerCache, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.playerCache[query]; ok {
		return clonePlayerCache(p), nil
	}
	for _, p := range m.playerCache {
		if p.RankText == query {
			return clonePlayerCache(p), nil
		}
	}
	var best *PlayerCache
	for _, p := range m.playerCache {
		if p.Username != query {
			continue
		}
		if best == nil || p.UpdatedUnix > best.UpdatedUnix {
			best = p
		}
	}
	if best == nil {
		return nil, ErrNotFound
	}
	return clonePlayerCache(best), nil
}

func (m *Memory) GetPlayerCache(_ context.Context, qiuID string) (*PlayerCache, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.playerCache[qiuID]
	if !ok {
		return nil, ErrNotFound
	}
	return clonePlayerCache(p), nil
}

func (m *Memory) UpsertPlayerCache(_ context.Context, p PlayerCache) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	p.UpdatedAt = now.Format("2006-01-02 15:04:05")
	p.UpdatedUnix = now.Unix()
	m.playerCache[p.QiuID] = &p
	return nil
}

func (m *Memory) DeletePlayerCache(_ context.Context, qiuID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.playerCache, qiuID)
	return nil
}

func clonePlayerCache(p *PlayerCache) *PlayerCache {
	c := *p
	return &c
}
