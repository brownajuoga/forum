package repository

import "database/sql"

// PostRepository holds the database connection
type PostRepository struct {
    DB *sql.DB
}

func (r *PostRepository) CreatePost(post *models.Post) error {
    post.ID = uuid.New()
    post.CreatedAt = time.Now()

    tx, err := r.DB.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    _, err = tx.Exec(`
        INSERT INTO posts (id, user_id, title, content, created_at)
        VALUES (?, ?, ?, ?, ?)`,
        post.ID.String(),
        post.UserID.String(),
        post.Title,
        post.Content,
        post.CreatedAt,
    )
    if err != nil {
        return err
    }

    for _, category := range post.Categories {
        _, err = tx.Exec(`
            INSERT INTO post_categories (post_id, category_id)
            VALUES (?, ?)`,
            post.ID.String(),
            category.ID.String(),
        )
        if err != nil {
            return err
        }
    }

    return tx.Commit()
}

func (r *PostRepository) GetPostByID(id uuid.UUID) (*models.Post, error) {
    post := &models.Post{}
    var postID, userID string

    err := r.DB.QueryRow(`
        SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at
        FROM posts p
        JOIN users u ON p.user_id = u.id
        WHERE p.id = ?`,
        id.String(),
    ).Scan(
        &postID,
        &userID,
        &post.AuthorName,
        &post.Title,
        &post.Content,
        &post.CreatedAt,
    )
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("post with id %s not found", id)
        }
        return nil, err
    }

    post.ID, _ = uuid.Parse(postID)
    post.UserID, _ = uuid.Parse(userID)

    rows, err := r.DB.Query(`
        SELECT c.id, c.name
        FROM categories c
        JOIN post_categories pc ON c.id = pc.category_id
        WHERE pc.post_id = ?`,
        id.String(),
    )
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    for rows.Next() {
        var cat models.Category
        var catID string
        if err := rows.Scan(&catID, &cat.Name); err != nil {
            return nil, err
        }
        cat.ID, _ = uuid.Parse(catID)
        post.Categories = append(post.Categories, cat)
    }
    if err := rows.Err(); err != nil {
        return nil, err
    }

    err = r.DB.QueryRow(`
        SELECT
            COUNT(CASE WHEN reaction_type = 'like' THEN 1 END),
            COUNT(CASE WHEN reaction_type = 'dislike' THEN 1 END)
        FROM post_reactions
        WHERE post_id = ?`,
        id.String(),
    ).Scan(&post.LikeCount, &post.DislikeCount)
    if err != nil {
        return nil, err
    }

    return post, nil
}

func (r *PostRepository) enrichPost(post *models.Post) error {
    rows, err := r.DB.Query(`
        SELECT c.id, c.name
        FROM categories c
        JOIN post_categories pc ON c.id = pc.category_id
        WHERE pc.post_id = ?`,
        post.ID.String(),
    )
    if err != nil {
        return err
    }
    defer rows.Close()

    for rows.Next() {
        var cat models.Category
        var catID string
        if err := rows.Scan(&catID, &cat.Name); err != nil {
            return err
        }
        cat.ID, _ = uuid.Parse(catID)
        post.Categories = append(post.Categories, cat)
    }
    if err := rows.Err(); err != nil {
        return err
    }

    return r.DB.QueryRow(`
        SELECT
            COUNT(CASE WHEN reaction_type = 'like' THEN 1 END),
            COUNT(CASE WHEN reaction_type = 'dislike' THEN 1 END)
        FROM post_reactions
        WHERE post_id = ?`,
        post.ID.String(),
    ).Scan(&post.LikeCount, &post.DislikeCount)
}