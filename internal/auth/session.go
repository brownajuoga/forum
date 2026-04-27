package auth

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
)

const (
	CookieName   = "session_id"
	Session      = 24 * time.Hour
	CookieMaxAge = 604800
)

func Create(db *sql.DB, w http.ResponseWriter, user_id uuid.UUID) error {
	expires_at := time.Now().Add(Session)

	var new_session models.Session

	new_session = models.Session{
		ID:        uuid.Must(uuid.NewV4()),
		UserID:    user_id,
		ExpiresAt: expires_at,
	}

	repo := repositories.NewSessionRepo(db)
	if err := repo.CreateSession(&new_session); err != nil {
		return err
	}

	SetCookie(w, new_session.ID, CookieMaxAge)
	return nil
}

func Destroy(db *sql.DB, w http.ResponseWriter, r *http.Request) error {
	token, err := GetCookieValue(r)
	if err != nil {
		ClearCookie(w)
		return nil
	}

	repo := repositories.NewSessionRepo(db)
	err = repo.DeleteSession(token)
	ClearCookie(w)

	return err
}

func Validate(db *sql.DB, token uuid.UUID) (string, error) {
	repo := repositories.NewSessionRepo(db)
	s, err := repo.GetSessionByID(token)
	if err != nil {
		return "", err
	}

	if time.Now().After(s.ExpiresAt) {
		if err := repo.DeleteSession(s.ID); err != nil {
			return "", err
		}
		return "", errors.New("session expired")
	}

	return s.UserID.String(), nil
}
