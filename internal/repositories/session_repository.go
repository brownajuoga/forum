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

<<<<<<< HEAD
	var idStr, userIDStr string // Temporary variables to hold raw string values from the database

	// scan id and user_id as strings, then the rest go directly into the session struct
	err := sr.db.QueryRow(` 
		SELECT 	id,
=======
	var session_id, user_id string

	err := sr.db.QueryRow(`
		SELECT id,
>>>>>>> structure
				user_id,
				expires_at,
				created_at
		FROM sessions
		WHERE id = ?
	`, id.String()).Scan(
<<<<<<< HEAD
		&idStr ,	// receives the id as a string "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
		&userIDStr,	// receives the user_id as a string "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
=======
		&session.ID,
		&session.UserID,
>>>>>>> structure
		&session.ExpiresAt,
		&session.CreatedAt,
		&session.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

<<<<<<< HEAD
	session.ID, err = uuid.FromString(idStr) // Convert the id string to a uuid.UUID
	if err != nil {
		return nil, fmt.Errorf("GetSessionByID: invalid sesssion id %q: %w", idStr, err)
	}

	session.UserID, err = uuid.FromString(userIDStr) // Convert the user_id string to a uuid.UUID
	if err != nil {
		return nil, fmt.Errorf("GetSessionByID: invalid user_id %q: %w", userIDStr, err)
	}

	// Return the session struct with the correctly parsed UUIDs
=======
	session.ID, err = uuid.FromString(session_id)
	if err != nil {
		return nil, err
	}
	
	session.UserID, err = uuid.FromString(user_id)
	if err != nil {
		return nil, err
	}

>>>>>>> structure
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
