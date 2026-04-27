package auth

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

<<<<<<< HEAD
			parseUserID, err := uuid.FromString(user_id) // Validate that the user_id from the session is not a valid UUID
			if err != nil {
				auth.ClearCookie(w) // Clean up the bad cookie if parsing fails
				http.Redirect(w, r, "/login", http.StatusSeeOther) // Redirect to login page instead of showing an error
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, parseUserID)
=======
			parsedUserID, err := uuid.FromString(user_id)
			if err != nil {
				auth.ClearCookie(w)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, parsedUserID)
>>>>>>> structure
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
>>>>>>> structure
