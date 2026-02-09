package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/Pkra99/go_auth/internal/infrastructure/security/jwt"
)

// Define context key type for storing user data

type contextKey string

const (
	ContextUserID    contextKey = "userID"
	ContextUserEmail contextKey = "userEmail"
)

// helper function to extract userID from context

func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(ContextUserID).(string)
	return userID, ok
}

// Implement the middleware handler

func Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Missing authorization header", http.StatusUnauthorized)
			return
		}

		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			http.Error(w, "Invalid authorization header format", http.StatusUnauthorized)
			return
		}

		tokenString := parts[1]

		// Validate token
		claims, err := jwt.VerifyToken(tokenString)
		if err != nil {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}
		userID := claims.UserID
		ctx := context.WithValue(r.Context(), ContextUserID, userID)

		// 6d. Call next handler with updated context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}


// (Optional) Create role-based middleware
// - RequireRole(role string) func(http.Handler) http.Handler
// - Checks if user has required role in their claims
// - Returns 403 Forbidden if not authorized

// (Optional) Create helper for optional auth
// - OptionalAuth - doesn't fail if no token, just skips adding context
// - Useful for public routes that behave differently for logged-in users
