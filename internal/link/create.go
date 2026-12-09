package link

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"regexp"

	"github.com/JUSTINS88/zaps/internal/store"
	"github.com/google/uuid"
	"github.com/lib/pq"
)

var validSlug = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,50}$`)

func (s *Service) Create(ctx context.Context, originalLink, slug, host string, userID uuid.NullUUID, expiration_time sql.NullTime) (string, error) {
	// Checking if original link exist
	if originalLink == "" {
		return "", fmt.Errorf("%w: %s", ErrInvalidInput, "original link is required")
	}

	u, err := url.ParseRequestURI(originalLink)
	if err != nil {
		return "", fmt.Errorf("%w: %s", ErrInvalidInput, "invalid original link")
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("%w: %s", ErrInvalidInput, "invalid original link")
	}

	if u.Host == "" || u.Host == "zaps.my.id" || u.Host == host {
		return "", fmt.Errorf("%w: %s", ErrInvalidInput, "invalid original link")
	}

	// Checking if Slug exist
	if slug == "" {
		randomSlug, err := GenerateRandomSlug()
		if err != nil {
			return "", err
		}
		slug = randomSlug
	}

	if slug == "stats" || slug == "api" {
		return "", fmt.Errorf("%w: %s", ErrSlugConflict, "This slug cannot be used")
	}

	// Check is slug char is valid
	if !validSlug.MatchString(slug) {
		return "", fmt.Errorf("%w: %s", ErrInvalidInput, "Slug can only contain letters, numbers, '-' and '_' and within 1-50 characters")
	}

	// Insert into database
	createLinkRes, err := s.db.CreateNewLink(ctx, store.CreateNewLinkParams{
		OriginalLink:   originalLink,
		Slug:           slug,
		UserID:         userID,
		ExpirationTime: expiration_time,
	})

	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return "", fmt.Errorf("%w: %s", ErrSlugConflict, "The slug is already in use")
		}
		return "", err
	}

	return createLinkRes.Slug, nil
}
