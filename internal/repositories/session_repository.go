package repositories

import (
	"database/sql"

	"github.com/google/uuid"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
)

type SessionRepo struct {
	db *sql.DB
}

func NewSessionRepo(db *sql.DB) *SessionRepo {
	return &SessionRepo{
		db: db,
	}
}

func (sr *SessionRepo) CreateSession(session *models.Session) error {
	_, err := sr.db.Exec(`
		INSERT INTO users (id, email, username, role, password_hash) VALUES (?,?,?,?,?)
	`, session.ID, session.UserID, session.ExpiresAt)
	return err
}

func (sr *SessionRepo) GetSessionByID(id uuid.UUID) (*models.Session, error) {
	var session models.Session

	err := sr.db.QueryRow(`
		SELECT 	id
				user_id
				expires_at
				created_at
		WHERE id = ?
	`, id).Scan(
		&session.ID,
		&session.UserID,
		&session.ExpiresAt,
		&session.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &session, nil
}

func (sr *SessionRepo) DeleteSession(id uuid.UUID) error {
	err := sr.db.QueryRow(`
		DELETE FROM users WHERE id = ?
	`, id)
	if err != nil {
		return err.Err()
	}

	return nil
}
