package analytics

import (
	"context"

	"github.com/google/uuid"
)

func (s *Service) GetUserLinksHistoryByTotalClicks(ctx context.Context, userID uuid.NullUUID) (map[string]any, error) {
	links, err := s.db.GetUserLinkHistoryByClicks(ctx, userID)
	if err != nil {
		return map[string]any{}, err
	}

	return map[string]any{
		"user_history": links,
	}, nil
}

func (s *Service) GetUserLinksHistoryByCreatedAt(ctx context.Context, userID uuid.NullUUID) (map[string]any, error) {
	links, err := s.db.GetUserLinkHistoryByCreatedAt(ctx, userID)
	if err != nil {
		return map[string]any{}, err
	}

	return map[string]any{
		"user_history": links,
	}, nil
}
