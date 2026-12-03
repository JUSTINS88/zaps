package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JUSTINS88/zaps/internal/auth"
	"github.com/google/uuid"
)

func TestIsAuthenticated(t *testing.T) {
	const secret = "test-secret-key"
	userID := uuid.New()

	validToken, err := auth.MakeAccessToken(userID, secret, time.Minute)
	if err != nil {
		t.Fatalf("failed to create valid token: %v", err)
	}

	expiredToken, err := auth.MakeAccessToken(userID, secret, -time.Minute)
	if err != nil {
		t.Fatalf("failed to create expired token: %v", err)
	}

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
		wantCalled bool
	}{
		{
			name:       "missing authorization header",
			authHeader: "",
			wantStatus: http.StatusUnauthorized,
			wantCalled: false,
		},
		{
			name:       "invalid prefix",
			authHeader: "Basic " + validToken,
			wantStatus: http.StatusUnauthorized,
			wantCalled: false,
		},
		{
			name:       "empty bearer token",
			authHeader: "Bearer ",
			wantStatus: http.StatusUnauthorized,
			wantCalled: false,
		},
		{
			name:       "invalid token",
			authHeader: "Bearer not-a-jwt",
			wantStatus: http.StatusUnauthorized,
			wantCalled: false,
		},
		{
			name:       "expired token",
			authHeader: "Bearer " + expiredToken,
			wantStatus: http.StatusUnauthorized,
			wantCalled: false,
		},
		{
			name:       "valid token",
			authHeader: "Bearer " + validToken,
			wantStatus: http.StatusOK,
			wantCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				gotID, err := GetUserID(r.Context())
				if err != nil {
					t.Errorf("GetUserID() unexpected error: %v", err)
				}
				if gotID != userID {
					t.Errorf("GetUserID() = %q, want %q", gotID, userID)
				}
				w.WriteHeader(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()

			IsAuthenticated(secret, nil)(next).ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if called != tt.wantCalled {
				t.Errorf("next called = %v, want %v", called, tt.wantCalled)
			}
		})
	}
}

func TestGetUserID_Missing(t *testing.T) {
	_, err := GetUserID(context.Background())
	if err != ErrNoUserIDInContext {
		t.Errorf("GetUserID() error = %v, want %v", err, ErrNoUserIDInContext)
	}
}
