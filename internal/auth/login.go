package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/JUSTINS88/zaps/internal/store"
)

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (s *Service) Login(ctx context.Context, email, password, secretKey string) (LoginResponse, error) {
	user, err := s.db.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return LoginResponse{}, errors.New("Email not found")
		}
		return LoginResponse{}, err
	}

	cHashedPw, err := CheckPasswordHash(password, user.PasswordHash)
	if !cHashedPw || err != nil {
		return LoginResponse{}, errors.New("username or password is correct")
	}

	token, err := MakeAccessToken(user.ID, secretKey, 15*time.Minute)
	if err != nil {
		return LoginResponse{}, err
	}

	refreshToken := MakeRefreshToken()

	_, err = s.db.CreateRefreshToken(ctx, store.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(720 * time.Hour),
	})
	if err != nil {
		return LoginResponse{}, err
	}

	return LoginResponse{
		AccessToken:  token,
		RefreshToken: refreshToken,
	}, nil
}
