package link

import (
	"context"
	"fmt"
	"time"
)

func (s *Service) increaseClick(ctx context.Context, slug string) error {
	rows, err := s.db.UpdateClicks(ctx, slug)
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("Slug not found")
	}
	return nil
}

func (s *Service) trackClicks(slug string) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := s.increaseClick(ctx, slug); err != nil {
		s.logger.Error("failed to increase click", "slug", slug, "error", err)
	}
}
