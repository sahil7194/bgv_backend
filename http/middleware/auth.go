package middleware

import (
	"context"
	"net/http"
	"strings"

	"backend_bgv/utils"
)

type ctxKey int

const (
	userIDKey ctxKey = iota
	claimsKey
)

// Authenticate rejects requests without a valid "Authorization: Bearer <jwt>" header.
func Authenticate(jwt *utils.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			scheme, token, found := strings.Cut(header, " ")
			if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
				utils.Error(w, http.StatusUnauthorized, "missing or malformed authorization header")
				return
			}

			claims, err := jwt.Parse(strings.TrimSpace(token))
			if err != nil {
				utils.Error(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			userID, err := claims.UserID()
			if err != nil {
				utils.Error(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, userID)
			ctx = context.WithValue(ctx, claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserIDFromContext(ctx context.Context) (int32, bool) {
	id, ok := ctx.Value(userIDKey).(int32)
	return id, ok
}

func ClaimsFromContext(ctx context.Context) (*utils.Claims, bool) {
	c, ok := ctx.Value(claimsKey).(*utils.Claims)
	return c, ok
}
