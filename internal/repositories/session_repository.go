package repositories

import (
	"database/sql"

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

	var session_id, user_id string

	err := sr.db.QueryRow(`
		SELECT id,
				user_id,
				expires_at,
				created_at
		FROM sessions
		WHERE id = ?
	`, id.String()).Scan(
		&session.ID,
		&session.UserID,
		&session.ExpiresAt,
		&session.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	session.ID, err = uuid.FromString(session_id)
	if err != nil {
		return nil, err
	}
	
	session.UserID, err = uuid.FromString(user_id)
	if err != nil {
		return nil, err
	}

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
