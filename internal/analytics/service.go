package analytics

import (
	"log/slog"

	"github.com/JUSTINS88/zaps/internal/store"
)

type Service struct {
	db     *store.Queries
	logger *slog.Logger
}

func NewService(db *store.Queries, logger *slog.Logger) *Service {
	return &Service{
		db:     db,
		logger: logger,
	}
}
