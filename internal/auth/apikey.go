package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"

	"github.com/JUSTINS88/zaps/internal/store"
	"github.com/google/uuid"
)

func (s *Service) CreateAPIKey(ctx context.Context, userID uuid.UUID) (string, error) {
	apiKey := GenerateAPIKey()
	hashedKey := HashAPIKey(apiKey)

	if err := s.db.SetUserAPIKeyHash(ctx, store.SetUserAPIKeyHashParams{
		ID:         userID,
		ApiKeyHash: sql.NullString{String: hashedKey, Valid: true},
	}); err != nil {
		return "", fmt.Errorf("failed to set user API key hash: %w", err)
	}

	return apiKey, nil
}

func (s *Service) GetUserIDByAPIKey(ctx context.Context, rawKey string) (uuid.UUID, error) {
	keyHash := HashAPIKey(rawKey)
	return s.db.GetUserIDByAPIKeyHash(ctx, sql.NullString{String: keyHash, Valid: true})
}

func GenerateAPIKey() string {
	key := make([]byte, 32)
	rand.Read(key)

	encodedStr := hex.EncodeToString(key)
	return "zaps_" + encodedStr
}

func HashAPIKey(key string) string {
	hashedBytes := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hashedBytes[:])
}
