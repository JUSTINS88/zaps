package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"
)

func (s *Service) CheckUserRefreshToken(ctx context.Context, refreshToken, jwtSecretKey string) (string, error) {
	if refreshToken == "" {
		return "", errors.New("Refresh Token Not Found")
	}

	userID, err := s.db.GetUserFromRefreshToken(ctx, refreshToken)
	if err != nil {
		return "", errors.New("Refresh Token Not Found")
	}

	newAccessToken, err := MakeAccessToken(userID.ID, jwtSecretKey, 15*time.Minute)
	if err != nil {
		return "", err
	}

	return newAccessToken, nil
}

func MakeRefreshToken() string {
	key := make([]byte, 32)
	rand.Read(key)

	encodedStr := hex.EncodeToString(key)
	return encodedStr
}
