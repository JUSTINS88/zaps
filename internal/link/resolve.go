package link

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

func (s *Service) GetOriginalLink(ctx context.Context, slug string) (string, error) {
	// Check in cache
	if originalLink, ok := s.cache.Get(slug); ok {
		go s.trackClicks(slug)
		return originalLink, nil
	}

	// Not found in cache, search in DB
	link, err := s.db.GetOriginalLinkFromSlug(ctx, slug)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("%w: %s", ErrLinkNotFound, slug)
		}
		return "", err
	}

	go s.trackClicks(slug)

	// Set cache after found in DB
	s.cache.Set(slug, link.OriginalLink, link.ExpirationTime)
	return link.OriginalLink, nil
}
