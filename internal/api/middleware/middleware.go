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
<<<<<<< HEAD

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
=======
			
			// Cookie is missing or invalid, redirect to login page
			token, err := auth.GetCookieValue(r)
			if err != nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther) // Redirect to login page if not authenticated
				return
			}

			// Session token is invalid or expired, clear cookie and redirect to login page
			user_id, err := auth.Validate(db, token)
			if err != nil {
				auth.ClearCookie(w) // Clean up the bad cookie if validation fails
				http.Redirect(w, r, "/login", http.StatusSeeOther) // Redirect to login page instead of showing an error
				return
			}

			parseUserID, err := uuid.FromString(user_id) // Validate that the user_id from the session is not a valid UUID
			if err != nil {
				auth.ClearCookie(w) // Clean up the bad cookie if parsing fails
				http.Redirect(w, r, "/login", http.StatusSeeOther) // Redirect to login page instead of showing an error
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, parseUserID)
>>>>>>> e7c32bb (refactor(middleware): improve authentication flow and error handling in RequireAuth)
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserID(r *http.Request) (uuid.UUID, bool) {
	userID, ok := r.Context().Value(UserIDKey).(uuid.UUID)
	return userID, ok
<<<<<<< HEAD
}
=======
}
>>>>>>> e7c32bb (refactor(middleware): improve authentication flow and error handling in RequireAuth)
