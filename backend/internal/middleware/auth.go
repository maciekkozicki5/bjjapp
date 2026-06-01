package middleware

import (
	"context"
	"net/http"
	"strings"

	"rolldex/backend/pkg/apperr"
	"rolldex/backend/pkg/response"
	"rolldex/backend/pkg/token"
)

// contextKey is an unexported type for context keys in this package.
// Prevents collisions with keys from other packages.
type contextKey string

const claimsKey contextKey = "claims"

// Auth returns a middleware that validates the Bearer JWT in the Authorization header.
// On success, injects the parsed claims into the request context.
func Auth(tokens *token.Manager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Error(w, apperr.ErrUnauthorized)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				response.Error(w, apperr.ErrInvalidToken)
				return
			}

			claims, err := tokens.Parse(parts[1])
			if err != nil {
				response.Error(w, apperr.ErrInvalidToken)
				return
			}

			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClaimsFromContext extracts the JWT claims from the request context.
// Returns nil if not present — callers behind the Auth middleware can safely assume non-nil.
func ClaimsFromContext(ctx context.Context) *token.Claims {
	c, _ := ctx.Value(claimsKey).(*token.Claims)
	return c
}
