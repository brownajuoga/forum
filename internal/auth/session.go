package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"time"

	"github.com/google/uuid"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
)

const (
	CookieName = "session_id"
	Session = 24 * time.Hour
	CookieMaxAge = 604800
)

func GenerateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func Create(db *sql.DB, w http.ResponseWriter, user_id uuid.UUID) error {
	token, err := GenerateToken()
	if err != nil {
		return err
	}

	expires_at := time.Now().Add(Session)

	var new_session models.Session

	new_session = models.Session{
		ID: uuid.New(),
		UserID: user_id,
		ExpiresAt: expires_at,
	}

	repo := repositories.NewSessionRepo(db)
	repo.CreateSession(&new_session)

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
	repo.DeleteSession(token)
	ClearCookie(w)
	
	return err
}

func Validate(db *sql.DB, token uuid.UUID) (string, error) {
	repo:= repositories.NewSessionRepo(db)
	s, err := repo.GetSessionByID(token)
	if err != nil {
		return "", nil
	}

	if time.Now().After(s.ExpiresAt) {
		repo.DeleteSession(s.ID)
	}

	return s.UserID.String(), nil
}