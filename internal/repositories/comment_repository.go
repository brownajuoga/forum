package repositories

import (
	"database/sql"

	"github.com/google/uuid"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
)

type SQLiteCommentRepository struct {
	db *sql.DB
}

func NewCommentRepository(db *sql.DB) *SQLiteCommentRepository {
	return &SQLiteCommentRepository{db: db}
}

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
		SELECT id, post_id, user_id, parent_id, content, depth, created_at 
		FROM comments 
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
		err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.ParentID, &c.Content, &c.Depth, &c.CreatedAt)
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
        SELECT c.id, c.post_id, c.user_id, c.parent_id, c.content, c.depth, c.created_at 
        FROM comments c
        WHERE c.post_id = ? AND c.parent_id IS NULL
        ORDER BY c.created_at ASC`

		rows, err := r.db.Query(query, postID.String())

        for rows.Next() {
        c := &models.Comment{}
        // Temporary "cups" to catch the text
        var idStr, postIDStr, userIDStr string
        var parentIDStr sql.NullString

        // Scan into the temporary strings
        err := rows.Scan(&idStr, &postIDStr, &userIDStr, &parentIDStr, &c.Content, &c.Depth, &c.CreatedAt)
        if err != nil {
            return nil, err
        }

        // Now move the data from the strings into the actual UUID fields
        c.ID = uuid.FromStringOrNil(idStr)
        c.PostID = uuid.FromStringOrNil(postIDStr)
        c.UserID = uuid.FromStringOrNil(userIDStr)
        
        if parentIDStr.Valid {
            pID := uuid.FromStringOrNil(parentIDStr.String)
            c.ParentID = &pID
        }
        comments = append(comments, c)
    }

	
