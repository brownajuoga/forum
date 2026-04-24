package repositories

import (
<<<<<<< HEAD
    "database/sql"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
    "github.com/gofrs/uuid/v5"
=======
	"database/sql"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
>>>>>>> fcharles
)

type sessionRepository struct {
    db *sql.DB
}

func NewSessionRepository(db *sql.DB) SessionRepository {
    return &sessionRepository{db: db}
}

<<<<<<< HEAD
func (r *sessionRepository) CreateSession(session *models.Session) error {
    query := `INSERT INTO sessions (id, user_id, expires_at, created_at) VALUES (?, ?, ?, ?)`
    _, err := r.db.Exec(query, session.ID.String(), session.UserID.String(), session.ExpiresAt, session.CreatedAt)
    return err
}

func (r *sessionRepository) GetSessionByID(id uuid.UUID) (*models.Session, error) {
    query := `SELECT id, user_id, expires_at, created_at FROM sessions WHERE id = ? AND expires_at > datetime('now')`
    row := r.db.QueryRow(query, id.String())
    
    var session models.Session
    var idStr, userIDStr string
    err := row.Scan(&idStr, &userIDStr, &session.ExpiresAt, &session.CreatedAt)
    if err == sql.ErrNoRows {
        return nil, nil
    }
    if err != nil {
        return nil, err
    }
    session.ID, err = uuid.FromString(idStr)
    if err != nil {
        return nil, err
    }
    session.UserID, err = uuid.FromString(userIDStr)
    return &session, err
}

func (r *sessionRepository) DeleteSession(id uuid.UUID) error {
    query := `DELETE FROM sessions WHERE id = ?`
    _, err := r.db.Exec(query, id.String())
    return err
}
=======
func (sr *SessionRepo) CreateSession(session *models.Session) error {
	_, err := sr.db.Exec(`
		INSERT INTO sessions (id, user_id, expires_at) VALUES (?,?,?)
		ON CONFLICT (user_id) DO UPDATE SET id = excluded.id, expires_at = excluded.expires_at, created_at = CURRENT_TIMESTAMP
	`, session.ID.String(), session.UserID.String(), session.ExpiresAt)
	return err
}

func (sr *SessionRepo) GetSessionByID(id uuid.UUID) (*models.Session, error) {
	var session models.Session

	err := sr.db.QueryRow(`
		SELECT 	id,
				user_id,
				expires_at,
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
	_, err := sr.db.Exec(`
		DELETE FROM sessions WHERE id = ?
	`, id.String())
	if err != nil {
		return err
	}

	return nil
}
>>>>>>> fcharles
