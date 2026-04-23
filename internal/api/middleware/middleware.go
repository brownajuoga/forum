package auth

import (
	"context"
	"database/sql"
	"net/http"

	"github.com/google/uuid"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/auth"
)

type context_key string

const UserIDKey context_key = "user ID"

func RequireAuth(db *sql.DB) func(http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, err := auth.GetCookieValue(r)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}

			user_id, err := auth.Validate(db, token)
			if err != nil {
				auth.ClearCookie(w)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, user_id)
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserID(r *http.Request) (uuid.UUID, bool) {
	user_id, ok := r.Context().Value(UserIDKey).(uuid.UUID)
	return user_id, ok
}
