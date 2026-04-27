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
	// Step 1: Temporary string variables to receive raw text from SQLite
	var idStr, userIDStr string

	// Step 2: Scan id and user_id into strings, rest go directly into the struct
	err := sr.db.QueryRow(`
		SELECT  id,
=======
	var idStr, userIDStr string // Temporary variables to hold raw string values from the database

	// scan id and user_id as strings, then the rest go directly into the session struct
	err := sr.db.QueryRow(` 
		SELECT 	id,
>>>>>>> a3c2295 (refactor(session_repository): update GetSessionByID to parse UUIDs from strings)
				user_id,
				expires_at,
				created_at
		FROM sessions
		WHERE id = ?
	`, id.String()).Scan(
<<<<<<< HEAD
		&idStr,     // receives raw text "xxxxxxxx-xxxx-..."
		&userIDStr, // receives raw text "xxxxxxxx-xxxx-..."
=======
		&idStr ,	// receives the id as a string "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
		&userIDStr,	// receives the user_id as a string "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
>>>>>>> a3c2295 (refactor(session_repository): update GetSessionByID to parse UUIDs from strings)
		&session.ExpiresAt,
		&session.CreatedAt,
		&session.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

<<<<<<< HEAD
	// Step 3: Convert the id string → uuid.UUID
	session.ID, err = uuid.FromString(idStr)
	if err != nil {
		return nil, fmt.Errorf("GetSessionByID: invalid session id %q: %w", idStr, err)
	}

	// Step 4: Convert the user_id string → uuid.UUID
	session.UserID, err = uuid.FromString(userIDStr)
=======
	session.ID, err = uuid.FromString(idStr) // Convert the id string to a uuid.UUID
	if err != nil {
		return nil, fmt.Errorf("GetSessionByID: invalid sesssion id %q: %w", idStr, err)
	}

	session.UserID, err = uuid.FromString(userIDStr) // Convert the user_id string to a uuid.UUID
>>>>>>> a3c2295 (refactor(session_repository): update GetSessionByID to parse UUIDs from strings)
	if err != nil {
		return nil, fmt.Errorf("GetSessionByID: invalid user_id %q: %w", userIDStr, err)
	}

<<<<<<< HEAD
	// Step 5: Return the correctly populated session
=======
	// Return the session struct with the correctly parsed UUIDs
>>>>>>> a3c2295 (refactor(session_repository): update GetSessionByID to parse UUIDs from strings)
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
