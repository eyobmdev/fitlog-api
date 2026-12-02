package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/eyobmdev/femProject/internal/store"
	"github.com/eyobmdev/femProject/internal/tokens"
	"github.com/eyobmdev/femProject/internal/utils"
)

type UserMiddleware struct {
	userStore store.UserStore
}

func NewUserMiddleware(userStore store.UserStore) *UserMiddleware {
	return &UserMiddleware{
		userStore: userStore,
	}
}

// Context key for storing the authenticated user.
type contextKey string

const userContextKey contextKey = "user"

// Attach the user to the request context.
func setUser(r *http.Request, user *store.User) *http.Request {
	ctx := context.WithValue(r.Context(), userContextKey, user)
	return r.WithContext(ctx)
}

// Retrieve the user from the request context.
func GetUser(r *http.Request) *store.User {
	user, _ := r.Context().Value(userContextKey).(*store.User)
	return user
}

// Authenticate identifies the requester.
// If no token is provided, the requester is anonymous.
func (um *UserMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		w.Header().Add("Vary", "Authorization")

		authHeader := r.Header.Get("Authorization")

		// No Authorization header: treat the requester as anonymous.
		if authHeader == "" {
			r = setUser(r, store.AnonymousUser)
			next.ServeHTTP(w, r)
			return
		}

		// Extract the Bearer token.
		headerParts := strings.Fields(authHeader)

		if len(headerParts) != 2 || !strings.EqualFold(headerParts[0], "Bearer") {
			utils.WriteJSON(w, http.StatusUnauthorized,
				utils.Envelope{"error": "invalid authorization header"})
			return
		}

		token := headerParts[1]

		// Look up the user associated with the token.
		user, err := um.userStore.GetUserToken(tokens.ScopeAuth, token)
		if err != nil {
			utils.WriteJSON(w, http.StatusInternalServerError,
				utils.Envelope{"error": "internal server error"})
			return
		}

		// The token doesn't exist or has expired.
		if user == nil {
			utils.WriteJSON(w, http.StatusUnauthorized,
				utils.Envelope{"error": "token expired or invalid"})
			return
		}

		// Attach the authenticated user to the request.
		r = setUser(r, user)

		// Continue to the next handler.
		next.ServeHTTP(w, r)
	})
}

// RequireUser ensures that the requester is authenticated.
func (um *UserMiddleware) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		user := GetUser(r)

		if user == nil || user.IsAnonymous() {
			utils.WriteJSON(w, http.StatusUnauthorized,
				utils.Envelope{"error": "you must be logged in to access this route"})
			return
		}

		next.ServeHTTP(w, r)
	})
}
