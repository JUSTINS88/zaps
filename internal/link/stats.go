package link

import (
	"context"
	"database/sql"
	"errors"

	"github.com/JUSTINS88/zaps/internal/store"
	"github.com/google/uuid"
)

func (s *Service) LinksStats(ctx context.Context, slug string, userID uuid.NullUUID) (store.GetNumberOfClicksRow, error) {
	clicks, err := s.db.GetNumberOfClicks(ctx, store.GetNumberOfClicksParams{
		Slug:   slug,
		UserID: userID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return store.GetNumberOfClicksRow{}, ErrSlugNotFound
		}
		s.logger.Error("Failed to get links stats", "error", err)
		return store.GetNumberOfClicksRow{}, errors.New("Internal Server Error")
	}
	return clicks, nil
}

func (s *Service) LinksCount(ctx context.Context) (int64, error) {
	count, err := s.db.CountLinks(ctx)
	if err != nil {
		s.logger.Error("Failed to count links", "error", err)
		return 0, errors.New("Internal Server Error")
	}
	return count, nil
}
