package link

import (
	"context"
	"database/sql"
	"errors"

	"github.com/JUSTINS88/zaps/internal/store"
)

func (s *Service) LinksStats(ctx context.Context, slug string) (store.GetNumberOfClicksRow, error) {
	clicks, err := s.db.GetNumberOfClicks(ctx, slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return store.GetNumberOfClicksRow{}, ErrSlugNotFound
		}
		s.logger.Error("Failed to get links stats", "error", err)
		return store.GetNumberOfClicksRow{}, errors.New("Internal Server Error")
	}
	return clicks, nil
}
