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

func (r *PostRepository) GetPostByID(id int) (*models.Post, error) {
    query := `
        SELECT id, user_id, title, content, category_id, created_at
        FROM posts
        WHERE id = ?
    `

    row := r.DB.QueryRow(query, id)

    post := &models.Post{}

    err := row.Scan(
        &post.ID,
        &post.UserID,
        &post.Title,
        &post.Content,
        &post.CategoryID,
        &post.CreatedAt,
    )
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("post with id %d not found", id)
        }
        return nil, err
    }

    return post, nil
}

func (r *PostRepository) GetAllPosts() ([]*models.Post, error) {
    query := `
        SELECT id, user_id, title, content, category_id, created_at
        FROM posts
        ORDER BY created_at DESC
    `

    rows, err := r.DB.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    posts := []*models.Post{}

    for rows.Next() {
        post := &models.Post{}

        err := rows.Scan(
            &post.ID,
            &post.UserID,
            &post.Title,
            &post.Content,
            &post.CategoryID,
            &post.CreatedAt,
        )
        if err != nil {
            return nil, err
        }

        posts = append(posts, post)
    }

    if err := rows.Err(); err != nil {
        return nil, err
    }

    return posts, nil
}

func (r *PostRepository) UpdatePost(post *models.Post) error {
    query := `
        UPDATE posts
        SET title = ?,
            content = ?,
            category_id = ?
        WHERE id = ?
    `

    result, err := r.DB.Exec(query,
        post.Title,
        post.Content,
        post.CategoryID,
        post.ID,
    )
    if err != nil {
        return err
    }

    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return err
    }

    if rowsAffected == 0 {
        return fmt.Errorf("post with id %d not found", post.ID)
    }

    return nil
}

func (s *PostService) DeletePost(id int) error {
    if id <= 0 {
        return fmt.Errorf("invalid post id")
    }

    return s.repo.DeletePost(id)
}