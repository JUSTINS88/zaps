package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/JUSTINS88/zaps/internal/auth"
)

type contextKey string

const userIDKey contextKey = "userID"

func AuthMiddleware(jwtSecretKey string, required bool, authService *auth.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if apiKey := r.Header.Get("X-API-Key"); apiKey != "" {
				userID, err := authService.GetUserIDByAPIKey(r.Context(), apiKey)
				if err != nil {
					http.Error(w, "invalid api key", http.StatusUnauthorized)
					return
				}
				r = r.WithContext(context.WithValue(r.Context(), userIDKey, userID))
				next.ServeHTTP(w, r)
				return
			}

			token, err := extractBearerToken(r.Header)
			if err != nil {
				if !required {
					next.ServeHTTP(w, r)
					return
				} else {
					http.Error(w, err.Error(), http.StatusUnauthorized)
					return
				}
			}

			userID, err := auth.ValidateAccessToken(token, jwtSecretKey)
			if err != nil {
				http.Error(w, err.Error(), http.StatusUnauthorized)
				return
			}

			r = r.WithContext(context.WithValue(r.Context(), userIDKey, userID))
			next.ServeHTTP(w, r)
		})
	}
}

func IsAuthenticated(jwtSecretKey string, authService *auth.Service) func(http.Handler) http.Handler {
	return AuthMiddleware(jwtSecretKey, true, authService)
}

func OptionalAuth(jwtSecretKey string, authService *auth.Service) func(http.Handler) http.Handler {
	return AuthMiddleware(jwtSecretKey, false, authService)
}

func extractBearerToken(headers http.Header) (string, error) {
	authorization := headers.Get("Authorization")
	if authorization == "" {
		return "", ErrNoAuthorizationHeader
	}

	const prefix = "Bearer "
	if !strings.HasPrefix(authorization, prefix) {
		return "", ErrInvalidAuthorizationHeader
	}

	token := strings.TrimPrefix(authorization, prefix)
	if token == "" {
		return "", ErrInvalidAuthorizationHeader
	}

	return token, nil
}

func GetUserID(ctx context.Context) (uuid.UUID, error) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, ErrNoUserIDInContext
	}
	return id, nil
}
