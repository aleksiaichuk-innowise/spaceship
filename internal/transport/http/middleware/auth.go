package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/aleksiaichuk-innowise/spaceship/internal/service"
	"github.com/aleksiaichuk-innowise/spaceship/pkg/httpresponse"
)

type contextKey string

const usernameContextKey contextKey = "username"

func RequireAuth(authService *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" || !strings.HasPrefix(header, "Bearer ") {
				httpresponse.WriteError(w, http.StatusUnauthorized, "unauthorized", "missing or malformed Authorization header", nil)
				return
			}

			tokenString := strings.TrimPrefix(header, "Bearer ")

			username, err := authService.ValidateToken(tokenString)
			if err != nil {
				httpresponse.WriteError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired token", nil)
				return
			}

			ctx := context.WithValue(r.Context(), usernameContextKey, username)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
