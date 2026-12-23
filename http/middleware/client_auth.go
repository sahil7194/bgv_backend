package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"backend_bgv/utils"
)

// ClientScope is the signed-in client and what they may see: employees of their
// company in their assigned lots.
type ClientScope struct {
	ClientID  int32
	CompanyID int32
	LotIDs    []int32
}

// HasLot reports whether the client is assigned to the lot.
func (s *ClientScope) HasLot(id int32) bool {
	for _, l := range s.LotIDs {
		if l == id {
			return true
		}
	}
	return false
}

// A ClientLoader returns these for a deactivated or missing (deleted) client.
var (
	ErrClientInactive = errors.New("client is inactive")
	ErrClientNotFound = errors.New("client not found")
)

// ClientLoader reads a client's scope from the database on every request, so
// deactivating a client or changing their lots takes effect at once.
type ClientLoader func(ctx context.Context, clientID int32) (*ClientScope, error)

const clientScopeKey ctxKey = 100

// AuthenticateClient accepts only client-portal tokens (their own issuer, so a
// staff token is refused here and a client token is refused on staff routes).
func AuthenticateClient(jwt *utils.JWTManager, load ClientLoader) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			scheme, token, found := strings.Cut(r.Header.Get("Authorization"), " ")
			if !found || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
				utils.Error(w, http.StatusUnauthorized, "missing or malformed authorization header")
				return
			}
			claims, err := jwt.Parse(strings.TrimSpace(token))
			if err != nil {
				utils.Error(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			id, err := claims.UserID()
			if err != nil {
				utils.Error(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			scope, err := load(r.Context(), id)
			if errors.Is(err, ErrClientInactive) {
				utils.Error(w, http.StatusForbidden, "account is inactive")
				return
			}
			if errors.Is(err, ErrClientNotFound) {
				utils.Error(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			if err != nil || scope == nil {
				utils.Error(w, http.StatusInternalServerError, "something went wrong")
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientScopeKey, scope)))
		})
	}
}

// ClientScopeFromContext is the client's scope on client-portal routes, nil on staff routes.
func ClientScopeFromContext(ctx context.Context) *ClientScope {
	s, _ := ctx.Value(clientScopeKey).(*ClientScope)
	return s
}
