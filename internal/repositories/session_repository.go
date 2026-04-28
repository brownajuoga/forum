package repositories

import (
	"database/sql"
	"fmt"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
)

type SessionRepo struct {
	db *sql.DB
}

func NewSessionRepo(db *sql.DB) *SessionRepo {
	return &SessionRepo{db: db}
}

func (sr *SessionRepo) CreateSession(session *models.Session) error {
	_, err := sr.db.Exec(`
		INSERT INTO sessions (id, user_id, expires_at) VALUES (?,?,?)
		ON CONFLICT (user_id) DO UPDATE SET id = excluded.id, expires_at = excluded.expires_at, created_at = CURRENT_TIMESTAMP
	`, session.ID.String(), session.UserID.String(), session.ExpiresAt)
	return err
}

func (sr *SessionRepo) GetSessionByID(id uuid.UUID) (*models.Session, error) {
	var session models.Session

	// Step 1: Temporary string variables to receive raw text from SQLite
	var idStr, userIDStr string

	// Step 2: Scan id and user_id into strings, rest go directly into the struct
	err := sr.db.QueryRow(`
		SELECT  id,
				user_id,
				expires_at,
				created_at
		FROM sessions
		WHERE id = ?
	`, id.String()).Scan(
		&idStr,     // receives raw text "xxxxxxxx-xxxx-..."
		&userIDStr, // receives raw text "xxxxxxxx-xxxx-..."
		&session.ExpiresAt,
		&session.CreatedAt,
		&session.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	// Step 3: Convert the id string → uuid.UUID
	session.ID, err = uuid.FromString(idStr)
	if err != nil {
		return nil, fmt.Errorf("GetSessionByID: invalid session id %q: %w", idStr, err)
	}

	// Step 4: Convert the user_id string → uuid.UUID
	session.UserID, err = uuid.FromString(userIDStr)
	if err != nil {
		return nil, fmt.Errorf("GetSessionByID: invalid user_id %q: %w", userIDStr, err)
	}

	// Step 5: Return the correctly populated session
	return &session, nil
}

func (sr *SessionRepo) DeleteSession(id uuid.UUID) error {
	_, err := sr.db.Exec(`
		DELETE FROM sessions WHERE id = ?
	`, id.String())
	if err != nil {
		return err
	}

	return nil
}
