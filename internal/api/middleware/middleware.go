package middleware

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/auth"
)

type context_key string

const UserIDKey context_key = "user ID"

func RequireAuth(db *sql.DB) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			// Cookie is missing or cannot be read
			token, err := auth.GetCookieValue(r)
			if err != nil {
				// Redirect to login instead of returning plain text
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			// Session token is invalid or expired
			user_id, err := auth.Validate(db, token)
			if err != nil {
				auth.ClearCookie(w) // clean up the bad cookie
				//  Redirect to login instead of returning plain text
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			// User ID from session is not a valid UUID
			parsedUserID, err := uuid.FromString(user_id)
			if err != nil {
				auth.ClearCookie(w) // clean up the corrupted cookie
				// Redirect to login instead of returning plain text
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			// All checks passed — attach the user ID to the request context
			ctx := context.WithValue(r.Context(), UserIDKey, parsedUserID)
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserID(r *http.Request) (uuid.UUID, bool) {
	userID, ok := r.Context().Value(UserIDKey).(uuid.UUID)
	return userID, ok
}
