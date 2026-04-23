package repository

import "database/sql"

// PostRepository holds the database connection
type PostRepository struct {
    DB *sql.DB
}

func (r *PostRepository) CreatePost(post *models.Post) error {
    query := `
        INSERT INTO posts (user_id, title, content, category_id, created_at)
        VALUES (?, ?, ?, ?, ?)
    `
	result, err := r.DB.Exec(query,
        post.UserID,
        post.Title,
        post.Content,
        post.CategoryID,
        post.CreatedAt,
    )
    if err != nil {
        return err
    }
	
	id, err := result.LastInsertId()
    if err != nil {
        return err
    }
    post.ID = int(id)
    return nil
}