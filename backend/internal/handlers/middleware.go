package handlers

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/Godwin-Coding/we-listen/backend/internal/auth"
)

// ctxKey is a private type for context keys, so no other package can clash with ours and won't overwrite our key
type ctxKey string

const userIDKey ctxKey = "userID"

// RequireAuth only lets requests with a valid "Authorization: Bearer <token>" through
func (h *Handler) RequireAuth(next http.Handler) (http.Handler) { // like a wrapper function that adds additional stuff to a fn
	return http.HandlerFunc( // converts the function we are making below into a http.Handler type so it can be used in the server
		func(w http.ResponseWriter, r *http.Request) { 
			// gets the token from the header (Authorization)
			header := r.Header.Get("Authorization")

			// checks if the token is written properly - has "Bearer " as per convention
			if !(strings.HasPrefix(header, "Bearer ")) { 
				log.Println("error @ RequireAuth : token has no 'Bearer: ' part")
				writeError(w, http.StatusUnauthorized, "missing or invalid token")
				return 
			}

			tokenStr := strings.TrimPrefix(header, "Bearer ")

			// checks the token's signature and expiry and returns the user id inside it.
			userID, err := auth.ParseToken(tokenStr, h.JWTSecret)
			if err != nil {
				log.Println("error @ RequireAuth : ParseToken method returns an error", err)
				writeError(w, http.StatusUnauthorized, "missing or invalid token")
				return
			}

			// makes a new context carrying the userID value, identified by userIDKey; its private ctxKey type means no other package can use the same key
			// contexts are never modified in place, so r.WithContext(ctx) makes a copy of the request with the new context attached
			ctx := context.WithValue(r.Context(), userIDKey, userID)
			next.ServeHTTP(w, r.WithContext(ctx))
		},
	)
}

//userIDFrom reads the id RequireAuth stored. ok is false if the route wasn't protected, i.e. we forgot to have the fn inside a wrapper
func userIDFrom(r *http.Request) (int, bool) {
	id, ok := r.Context().Value(userIDKey).(int) // the .(int) part is a type assertion, meaning its expecting an integer, ok will be false if its not an int
	return id, ok
}
