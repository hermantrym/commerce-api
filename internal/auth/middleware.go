package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/hermantrym/commerce-api/internal/repository"
)

// ContextKey is a custom type to prevent collision in context keys
type ContextKey string

const UserIDKey ContextKey = "userID"

// Middleware creates the authentication middleware.
func Middleware(userRepo repository.UserRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")

			// Allow unauthenticated access to playground or public query
			// If no header, just pass context empty (guest mode)
			if header == "" {
				next.ServeHTTP(w, r)
				return
			}

			// Validate Bearer Token format
			tokenString := ""
			if strings.HasPrefix(header, "Bearer ") {
				tokenString = strings.TrimPrefix(header, "Bearer ")
			} else {
				http.Error(w, "Invalid Authorization header format", http.StatusUnauthorized)
				return
			}

			// VERIFICATION STRATEGY
			// In Production: We verify Firebase ID Token here.
			// In Development: We treat the token as the UID directly for easy testing.
			firebaseUID := tokenString // Simulate verification success

			// Find User in Database
			user, err := userRepo.FindByFirebaseUID(firebaseUID)
			if err != nil {
				http.Error(w, "Database error during auth", http.StatusInternalServerError)
				return
			}

			// If user not found (but token is valid), they might be a new user (Register flow).
			// For queries that require auth, we return 401.
			if user == nil {
				// Special case: If it's a mutation for Register, we allow it.
				// But generally, we stop here if the user must exist.
				// For this simplified version, let's allow passing through,
				// but resolvers will check if ID exists.
				next.ServeHTTP(w, r)
				return
			}

			// Inject User ID (Database UUID) into Context
			// This allows resolvers to access ctx without knowing about HTTP headers
			ctx := context.WithValue(r.Context(), UserIDKey, user.ID.String())

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ForContext retrieves the UserID from context.
// Returns error if user is not authenticated.
func ForContext(ctx context.Context) (string, error) {
	raw, ok := ctx.Value(UserIDKey).(string)
	if !ok || raw == "" {
		return "", errors.New("access denied: user not authenticated")
	}
	return raw, nil
}
