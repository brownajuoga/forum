package repositories

import (
	"database/sql"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
)

// SQLiteCommentRepository is the actual worker that talks to SQLite
type SQLiteCommentRepository struct {
	db *sql.DB
}

// NewCommentRepository initializes the worker with a database connection
func NewCommentRepository(db *sql.DB) *SQLiteCommentRepository {
	return &SQLiteCommentRepository{db: db}
}

// Create: This is the INSERT query to save a comment
func (r *SQLiteCommentRepository) Create(comment *models.Comment) error {
	query := `
		INSERT INTO comments (id, post_id, user_id, parent_id, content, depth, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := r.db.Exec(query,
		comment.ID,
		comment.PostID,
		comment.UserID,
		comment.ParentID,
		comment.Content,
		comment.Depth,
		comment.CreatedAt,
	)
	return err
}

// ListCommentsByPost: This selects only top-level comments for a post
func (r *SQLiteCommentRepository) ListCommentsByPost(postID uuid.UUID) ([]*models.Comment, error) {
	query := `
		SELECT c.id, c.post_id, c.user_id, u.username, c.parent_id, c.content, c.depth, c.created_at
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE post_id = ? AND parent_id IS NULL
		ORDER BY created_at ASC`

	rows, err := r.db.Query(query, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*models.Comment
	for rows.Next() {
		c := &models.Comment{}
		err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.AuthorName, &c.ParentID, &c.Content, &c.Depth, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}

// ListCommentReplies: This selects replies to a specific comment
func (r *SQLiteCommentRepository) ListCommentReplies(parentID uuid.UUID) ([]*models.Comment, error) {
	query := `
		SELECT c.id, c.post_id, c.user_id, u.username, c.parent_id, c.content, c.depth, c.created_at
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE parent_id = ?
		ORDER BY created_at ASC`

	rows, err := r.db.Query(query, parentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []*models.Comment
	for rows.Next() {
		c := &models.Comment{}
		err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.AuthorName, &c.ParentID, &c.Content, &c.Depth, &c.CreatedAt)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}
