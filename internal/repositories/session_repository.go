package repositories

import (
    "database/sql"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
    "github.com/gofrs/uuid/v5"
)

type sessionRepository struct {
    db *sql.DB
}

func NewSessionRepository(db *sql.DB) SessionRepository {
    return &sessionRepository{db: db}
}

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