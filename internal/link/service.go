package link

import (
	"log/slog"

	"github.com/JUSTINS88/zaps/internal/store"
)

type Service struct {
	db     *store.Queries
	cache  *LinkCache
	logger *slog.Logger
}

func NewService(db *store.Queries, cache *LinkCache, logger *slog.Logger) *Service {
	return &Service{
		db:     db,
		cache:  cache,
		logger: logger,
	}
}
