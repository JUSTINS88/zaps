package auth

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"github.com/JUSTINS88/zaps/internal/store"
	"github.com/lib/pq"
)

func (s *Service) CreateUser(ctx context.Context, email, password string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return errors.New("email and password are required")
	}

	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return errors.New("invalid email")
	}

	hashedPw, err := HashPassword(password)
	if err != nil {
		return errors.New("failed to hash password")
	}

	_, err = s.db.CreateUser(ctx, store.CreateUserParams{
		Email:        email,
		PasswordHash: hashedPw,
	})
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == "23505" {
			return errors.New("email already in use")
		}
		return errors.New("failed to create user")
	}

	return nil
}
