package repositories

import (
    "database/sql"

    "github.com/gofrs/uuid/v5"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/models"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
 feat/comment-system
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

    // Handle ParentID: convert nil pointer to nil interface (SQL NULL)
    var parentID interface{}
    if comment.ParentID == nil {
        parentID = nil
    } else {
        parentID = comment.ParentID.String()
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

// ListCommentsByPost: This selects only top-level comments for a post
func (r *SQLiteCommentRepository) ListCommentsByPost(postID uuid.UUID) ([]*models.Comment, error) {
    query := `
        SELECT c.id, c.post_id, c.user_id, u.username, c.parent_id, c.content, c.depth, c.created_at
        FROM comments c
        JOIN users u ON u.id = c.user_id
        WHERE c.post_id = ? AND c.parent_id IS NULL
        ORDER BY c.created_at ASC`

    rows, err := r.db.Query(query, postID.String())
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var comments []*models.Comment
    for rows.Next() {
        c := &models.Comment{}
        var idStr, postIDStr, userIDStr, parentIDStr sql.NullString

        err := rows.Scan(&idStr, &postIDStr, &userIDStr, &c.AuthorName, &parentIDStr, &c.Content, &c.Depth, &c.CreatedAt)
        if err != nil {
            return nil, err
        }

        // Fix: Use .String field of sql.NullString
        if idStr.Valid {
            c.ID, err = uuid.FromString(idStr.String)
            if err != nil {
                return nil, err
            }
        }

        if postIDStr.Valid {
            c.PostID, err = uuid.FromString(postIDStr.String)
            if err != nil {
                return nil, err
            }
        }

        if userIDStr.Valid {
            c.UserID, err = uuid.FromString(userIDStr.String)
            if err != nil {
                return nil, err
            }
        }

        if parentIDStr.Valid {
            parentID, err := uuid.FromString(parentIDStr.String)
            if err != nil {
                return nil, err
            }
            c.ParentID = &parentID
        }

        comments = append(comments, c)
    }
    return comments, nil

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


func (r *SQLiteCommentRepository) ListCommentsByPost(postID uuid.UUID) ([]*models.Comment, error) {
	
	query := `
        SELECT c.id, c.post_id, c.user_id, c.parent_id, c.content, c.depth, c.created_at 
        FROM comments c
        WHERE c.post_id = ? AND c.parent_id IS NULL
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

		
		err := rows.Scan(&idStr, &postIDStr, &userIDStr, &parentIDStr, &c.Content, &c.Depth, &c.CreatedAt)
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



func (r *SQLiteCommentRepository) ListCommentReplies(parentID uuid.UUID) ([]*models.Comment, error) {

    query := `
        SELECT c.id, c.post_id, c.user_id, u.username, c.parent_id, c.content, c.depth, c.created_at
        FROM comments c
        JOIN users u ON u.id = c.user_id
        WHERE c.parent_id = ?
        ORDER BY c.created_at ASC`

	query := `
        SELECT id, post_id, user_id, parent_id, content, depth, created_at 
        FROM comments 
        WHERE parent_id = ?
        ORDER BY created_at ASC`

    
    query := `
        SELECT c.id, c.post_id, c.user_id, c.parent_id, c.content, c.depth, c.created_at 
        FROM comments c 
        WHERE c.parent_id = ?
        ORDER BY c.created_at ASC`

    
    rows, err := r.db.Query(query, parentID.String())
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var comments []*models.Comment
    for rows.Next() {
        c := &models.Comment{}
        var idStr, postIDStr, userIDStr, parentIDStr sql.NullString

        err := rows.Scan(&idStr, &postIDStr, &userIDStr, &c.AuthorName, &parentIDStr, &c.Content, &c.Depth, &c.CreatedAt)
    var comments []*models.Comment
    for rows.Next() {
        c := &models.Comment{}
        
        
        var idStr, postIDStr, userIDStr, pIDStr string

        
        err := rows.Scan(&idStr, &postIDStr, &userIDStr, &pIDStr, &c.Content, &c.Depth, &c.CreatedAt)

        if err != nil {
            return nil, err
        }


        // Fix: Use .String field of sql.NullString
        if idStr.Valid {
            c.ID, err = uuid.FromString(idStr.String)
            if err != nil {
                return nil, err
            }
        }

        if postIDStr.Valid {
            c.PostID, err = uuid.FromString(postIDStr.String)
            if err != nil {
                return nil, err
            }
        }

        if userIDStr.Valid {
            c.UserID, err = uuid.FromString(userIDStr.String)
            if err != nil {
                return nil, err
            }
        }

        if parentIDStr.Valid {
            parentUUID, err := uuid.FromString(parentIDStr.String)
            if err != nil {
                return nil, err
            }
            c.ParentID = &parentUUID
        }

        
        c.ID = uuid.FromStringOrNil(idStr)
        c.PostID = uuid.FromStringOrNil(postIDStr)
        c.UserID = uuid.FromStringOrNil(userIDStr)
        
        finalPID := uuid.FromStringOrNil(pIDStr)
        c.ParentID = &finalPID
        


        comments = append(comments, c)
    }
    return comments, nil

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
