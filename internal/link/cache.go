package link

import (
	"database/sql"
	"sync"
	"time"
)

type CacheItems struct {
	url       string
	expiresAt sql.NullTime
}

type LinkCache struct {
	mu    sync.RWMutex
	items map[string]CacheItems
}

func NewLinkCache() *LinkCache {
	return &LinkCache{
		items: make(map[string]CacheItems),
	}
}

func (cache *LinkCache) Set(slug, originalLink string, expiresAt sql.NullTime) {
	cache.mu.Lock()
	defer cache.mu.Unlock()

	if len(cache.items) >= 10000 {
		clear(cache.items)
	}
	cache.items[slug] = CacheItems{
		url:       originalLink,
		expiresAt: expiresAt,
	}
}

func (cache *LinkCache) Get(slug string) (string, bool) {
	cache.mu.RLock()
	defer cache.mu.RUnlock()

	url, ok := cache.items[slug]
	if !ok || url.expiresAt.Valid && time.Now().After(url.expiresAt.Time) {
		return "", false
	}
	return url.url, true
}
