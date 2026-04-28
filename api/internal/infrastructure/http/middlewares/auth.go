package middlewares

import (
	"context"
	"net/http"
	"strings"

	"auth-lab/internal/application"
	"auth-lab/internal/ports"
)

type contextKey string

const ClaimsContextKey contextKey = "claims"

func AuthMiddleware(authService application.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "missing Authorization header", http.StatusUnauthorized)
				return
			}

			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				http.Error(w, "invalid Authorization header format", http.StatusUnauthorized)
				return
			}

			token := parts[1]

			claims, err := authService.ValidateToken(r.Context(), token)
			if err != nil {
				http.Error(w, "unauthorized: "+err.Error(), http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), ClaimsContextKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetClaims(ctx context.Context) *ports.TokenClaims {
	claims, ok := ctx.Value(ClaimsContextKey).(*ports.TokenClaims)
	if !ok {
		return nil
	}
	return claims
}
