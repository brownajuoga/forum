package repositories

import (
    "database/sql"

    "github.com/gofrs/uuid/v5"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
)

type SQLiteCommentRepository struct {
    db *sql.DB
}

// DeleteSubtree implements [CommentRepository].
func (r *SQLiteCommentRepository) DeleteSubtree(commentID string) error {
	panic("unimplemented")
}

func NewCommentRepository(db *sql.DB) *SQLiteCommentRepository {
    return &SQLiteCommentRepository{db: db}
}

// Create a new comment
func (r *SQLiteCommentRepository) Create(comment *models.Comment) error {
    query := `
        INSERT INTO comments (id, post_id, user_id, parent_id, content, depth, created_at)
        VALUES (?, ?, ?, ?, ?, ?, ?)`

    var parentID interface{}
    if comment.ParentID != nil {
        parentID = comment.ParentID.String()
    } else {
        parentID = nil
    }

    _, err := r.db.Exec(query,
        comment.ID.String(),
        comment.PostID.String(),
        comment.UserID.String(),
        parentID,
        comment.Content,
        comment.Depth,
        comment.CreatedAt,
    )
    return err
}

// List top-level comments
func (r *SQLiteCommentRepository) ListCommentsByPost(postID uuid.UUID) ([]*models.Comment, error) {
    query := `
        SELECT c.id, c.post_id, c.user_id, u.username, c.parent_id, c.content, c.depth, c.created_at
        FROM comments c
        JOIN users u ON u.id = c.user_id
        WHERE c.post_id = ? AND c.parent_id IS NULL AND c.deleted_at IS NULL
        ORDER BY c.created_at ASC`

    rows, err := r.db.Query(query, postID.String())
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var comments []*models.Comment
    for rows.Next() {
        c := &models.Comment{}
        var idStr, postIDStr, userIDStr string
        var parentIDStr sql.NullString

        err := rows.Scan(&idStr, &postIDStr, &userIDStr, &c.AuthorName, &parentIDStr, &c.Content, &c.Depth, &c.CreatedAt)
        if err != nil {
            return nil, err
        }

        c.ID = uuid.FromStringOrNil(idStr)
        c.PostID = uuid.FromStringOrNil(postIDStr)
        c.UserID = uuid.FromStringOrNil(userIDStr)

        if parentIDStr.Valid {
            pID := uuid.FromStringOrNil(parentIDStr.String)
            c.ParentID = &pID
        }

        comments = append(comments, c)
    }
    return comments, nil
}

// List replies for a specific comment
func (r *SQLiteCommentRepository) ListCommentReplies(parentID uuid.UUID) ([]*models.Comment, error) {
    query := `
        SELECT c.id, c.post_id, c.user_id, u.username, c.parent_id, c.content, c.depth, c.created_at 
        FROM comments c 
        JOIN users u ON u.id = c.user_id
        WHERE c.parent_id = ? AND c.deleted_at IS NULL
        ORDER BY c.created_at ASC`

    rows, err := r.db.Query(query, parentID.String())
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var comments []*models.Comment
    for rows.Next() {
        c := &models.Comment{}
        var idStr, postIDStr, userIDStr, pIDStr string

        err := rows.Scan(&idStr, &postIDStr, &userIDStr, &c.AuthorName, &pIDStr, &c.Content, &c.Depth, &c.CreatedAt)
        if err != nil {
            return nil, err
        }

        c.ID = uuid.FromStringOrNil(idStr)
        c.PostID = uuid.FromStringOrNil(postIDStr)
        c.UserID = uuid.FromStringOrNil(userIDStr)

        finalPID := uuid.FromStringOrNil(pIDStr)
        c.ParentID = &finalPID

        comments = append(comments, c)
    }
    return comments, nil
}

// Recursive soft-delete logic
func (r *SQLiteCommentRepository) DeleteSubtree(commentID string) error {
    query := `
    WITH RECURSIVE descendants AS (
        SELECT id FROM comments WHERE id = ?
        UNION ALL
        SELECT c.id FROM comments c JOIN descendants d ON c.parent_id = d.id
    )
    UPDATE comments 
    SET content = '[This comment has been deleted]',
        user_id = NULL
    WHERE id IN (SELECT id FROM descendants);`
    _, err := r.db.Exec(query, commentID)
    return err
}

func (r *SQLiteCommentRepository) GetCommentByID(id uuid.UUID) (*models.Comment, error) {
	c := &models.Comment{}
	var idStr, postIDStr, userIDStr string
	var parentIDStr sql.NullString

	err := r.db.QueryRow(`
		SELECT c.id, c.post_id, c.user_id, u.username, c.parent_id, c.content, c.depth, c.created_at
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.id = ?
	`, id.String()).Scan(
		&idStr, &postIDStr, &userIDStr, &c.AuthorName,
		&parentIDStr, &c.Content, &c.Depth, &c.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	c.ID = uuid.FromStringOrNil(idStr)
	c.PostID = uuid.FromStringOrNil(postIDStr)
	c.UserID = uuid.FromStringOrNil(userIDStr)

	if parentIDStr.Valid {
		pID := uuid.FromStringOrNil(parentIDStr.String)
		c.ParentID = &pID
	}

	return c, nil
}
