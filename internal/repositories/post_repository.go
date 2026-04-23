package repositories

import (
	"database/sql"
<<<<<<< HEAD

	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"

	"github.com/gofrs/uuid/v5"
=======
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"

	"github.com/google/uuid"
>>>>>>> 1d1acfb (feat(repository): implemented transactional post creation and multi-table data attachment)
)

type postRepository struct {
	db *sql.DB
}

<<<<<<< HEAD
<<<<<<< HEAD
func NewPostRepo(db *sql.DB) *postRepository {
	return &postRepository{db: db}
}

func (r *postRepository) DB() *sql.DB {
<<<<<<< HEAD
	return r.db
=======
    return r.db
>>>>>>> fc6057d (refactor(repository): update UUID parsing to use FromString method and add likes/dislikes fields to Post model)
}

func (r *postRepository) CreatePost(post *models.Post) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	_, err = tx.Exec(`
		INSERT INTO posts (id, user_id, title, content)
		VALUES (?, ?, ?, ?)
	`, post.ID.String(), post.UserID.String(), post.Title, post.Content)
	if err != nil {
		tx.Rollback()
		return err
	}

	for _, cat := range post.Categories {
		_, err := tx.Exec(`
			INSERT INTO post_categories (post_id, category_id)
			VALUES (?, ?)
		`, post.ID.String(), cat.ID.String())
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *postRepository) GetPostByID(id uuid.UUID) (*models.Post, error) {
	post := &models.Post{}
<<<<<<< HEAD
	var postID, userID string
=======
	var postID string
	var userID string
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)

	err := r.db.QueryRow(`
		SELECT 
			p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON u.id = p.user_id
		WHERE p.id = ?
	`, id.String()).Scan(
		&postID,
		&userID,
		&post.AuthorName,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
	)
<<<<<<< HEAD
=======

>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)
	if err != nil {
		return nil, err
	}

<<<<<<< HEAD
<<<<<<< HEAD
	post.ID, err = uuid.FromString(postID)
=======
	post.ID, err = uuid.Parse(postID)
>>>>>>> fc3042b (refactor(repository): improve error handling and streamline post retrieval logic)
=======
	post.ID, _ = uuid.Parse(postID)
	post.UserID, _ = uuid.Parse(userID)

    	err = r.attachCategories(post)
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)
	if err != nil {
		return nil, err
	}

<<<<<<< HEAD
<<<<<<< HEAD
	post.UserID, err = uuid.FromString(userID)
=======
    	err = r.attachReactions(post)
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)
	if err != nil {
		return nil, err
	}

<<<<<<< HEAD
	catRows, err := r.db.Query(`
		SELECT c.id, c.name
		FROM categories c
		JOIN post_categories pc ON pc.category_id = c.id
		WHERE pc.post_id = ?
	`, post.ID.String())
	if err != nil {
		return nil, err
	}
	defer catRows.Close()

	for catRows.Next() {
		var cat models.Category
		var catID string
		if err := catRows.Scan(&catID, &cat.Name); err != nil {
			return nil, err
		}
<<<<<<< HEAD
		cat.ID, err = uuid.FromString(catID)
		if err != nil {
			return nil, err
		}
		post.Categories = append(post.Categories, cat)
	}

	post.LikeCount, post.DislikeCount, err = r.getReactionCounts(post.ID)
=======
		post.Categories = append(post.Categories, models.Category{
	        Name: name,
    })
	}

	reactionRows, err := r.db.Query(`
		SELECT reaction_type
		FROM post_reactions
		WHERE post_id = ?
	`, post.ID.String())
>>>>>>> fc6057d (refactor(repository): update UUID parsing to use FromString method and add likes/dislikes fields to Post model)
=======
	post.UserID, err = uuid.Parse(userID)
>>>>>>> fc3042b (refactor(repository): improve error handling and streamline post retrieval logic)
	if err != nil {
		return nil, err
	}

	// -------------------------
	// Categories (INLINE FIX)
	// -------------------------
	catRows, err := r.db.Query(`
		SELECT c.name
		FROM categories c
		JOIN post_categories pc ON pc.category_id = c.id
		WHERE pc.post_id = ?
	`, post.ID.String())
	if err != nil {
		return nil, err
	}
	defer catRows.Close()

	for catRows.Next() {
		var name string
		if err := catRows.Scan(&name); err != nil {
			return nil, err
		}
		post.Categories = append(post.Categories, name)
	}

	// -------------------------
	// Reactions (INLINE FIX)
	// -------------------------
	reactionRows, err := r.db.Query(`
		SELECT reaction_type
		FROM post_reactions
		WHERE post_id = ?
	`, post.ID.String())
	if err != nil {
		return nil, err
	}
	defer reactionRows.Close()

	for reactionRows.Next() {
		var rtype string
		if err := reactionRows.Scan(&rtype); err != nil {
			return nil, err
		}

		if rtype == "like" {
			post.Likes++
		} else if rtype == "dislike" {
			post.Dislikes++
		}
	}

=======
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)
	return post, nil
}

func (r *postRepository) ListAllPosts() ([]*models.Post, error) {
	rows, err := r.db.Query(`
		SELECT 
			p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON u.id = p.user_id
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post

	for rows.Next() {
		post := &models.Post{}
		var postID, userID string

		err := rows.Scan(
			&postID,
			&userID,
			&post.AuthorName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

<<<<<<< HEAD
		post.ID, err = uuid.FromString(postID)
=======
		post.ID, err = uuid.Parse(postID)
>>>>>>> fc3042b (refactor(repository): improve error handling and streamline post retrieval logic)
		if err != nil {
			return nil, err
		}

<<<<<<< HEAD
		post.UserID, err = uuid.FromString(userID)
		if err != nil {
			return nil, err
		}

		// Categories
		catRows, err := r.db.Query(`
			SELECT c.id, c.name
			FROM categories c
			JOIN post_categories pc ON pc.category_id = c.id
			WHERE pc.post_id = ?
		`, post.ID.String())
<<<<<<< HEAD
		if err != nil {
			return nil, err
=======
		if err == nil {
			for catRows.Next() {
				var name string
				catRows.Scan(&name)
				post.Categories = append(post.Categories, models.Category{
	                Name: name,
                })
			}
			catRows.Close()
>>>>>>> fc6057d (refactor(repository): update UUID parsing to use FromString method and add likes/dislikes fields to Post model)
		}
<<<<<<< HEAD
		for catRows.Next() {
			var cat models.Category
			var catID string
			if err := catRows.Scan(&catID, &cat.Name); err != nil {
				catRows.Close()
				return nil, err
=======

		// Reactions
		reactionRows, err := r.db.Query(`
			SELECT reaction_type
			FROM post_reactions
			WHERE post_id = ?
		`, post.ID.String())
		if err == nil {
			for reactionRows.Next() {
				var rtype string
				reactionRows.Scan(&rtype)

				if rtype == "like" {
					post.Likes++
				} else if rtype == "dislike" {
					post.Dislikes++
				}
>>>>>>> 7469d9c (chore(repository): add google/uuid dependency and clean up comments in post repository)
			}
			cat.ID, _ = uuid.FromString(catID)
			post.Categories = append(post.Categories, cat)
		}
		catRows.Close()

		// Reactions
		post.LikeCount, post.DislikeCount, err = r.getReactionCounts(post.ID)
=======
		post.UserID, err = uuid.Parse(userID)
>>>>>>> fc3042b (refactor(repository): improve error handling and streamline post retrieval logic)
		if err != nil {
			return nil, err
		}

		// -------------------------
		// Categories
		// -------------------------
		catRows, err := r.db.Query(`
			SELECT c.name
			FROM categories c
			JOIN post_categories pc ON pc.category_id = c.id
			WHERE pc.post_id = ?
		`, post.ID.String())
		if err == nil {
			for catRows.Next() {
				var name string
				catRows.Scan(&name)
				post.Categories = append(post.Categories, name)
			}
			catRows.Close()
		}

		// -------------------------
		// Reactions
		// -------------------------
		reactionRows, err := r.db.Query(`
			SELECT reaction_type
			FROM post_reactions
			WHERE post_id = ?
		`, post.ID.String())
		if err == nil {
			for reactionRows.Next() {
				var rtype string
				reactionRows.Scan(&rtype)

				if rtype == "like" {
					post.Likes++
				} else if rtype == "dislike" {
					post.Dislikes++
				}
			}
			reactionRows.Close()
		}

		posts = append(posts, post)
	}

	return posts, nil
}

func (r *postRepository) ListPostsByUser(userID uuid.UUID) ([]*models.Post, error) {
	rows, err := r.db.Query(`
		SELECT 
			p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON u.id = p.user_id
		WHERE p.user_id = ?
		ORDER BY p.created_at DESC
	`, userID.String())
<<<<<<< HEAD
=======

>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post

	for rows.Next() {
		post := &models.Post{}
<<<<<<< HEAD
		var postID, uid string
=======
		var postID string
		var uid string
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)

		err := rows.Scan(
			&postID,
			&uid,
			&post.AuthorName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
		post.ID, err = uuid.FromString(postID)
		if err != nil {
			return nil, err
		}
		post.UserID, err = uuid.FromString(uid)
		if err != nil {
			return nil, err
		}
=======
		post.ID, _ = uuid.FromString(postID)
		post.UserID, _ = uuid.FromString(uid)
>>>>>>> fc6057d (refactor(repository): update UUID parsing to use FromString method and add likes/dislikes fields to Post model)
=======
		post.ID, _ = uuid.Parse(postID)
		post.UserID, _ = uuid.Parse(uid)
>>>>>>> fc3042b (refactor(repository): improve error handling and streamline post retrieval logic)
=======
		post.ID, _ = uuid.Parse(postID)
		post.UserID, _ = uuid.Parse(uid)

		_ = r.attachCategories(post)
		_ = r.attachReactions(post)
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)

		posts = append(posts, post)
	}

	return posts, nil
}

func (r *postRepository) ListPostsByCategory(categoryID uuid.UUID) ([]*models.Post, error) {
	rows, err := r.db.Query(`
		SELECT 
			p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON u.id = p.user_id
		JOIN post_categories pc ON pc.post_id = p.id
		WHERE pc.category_id = ?
		ORDER BY p.created_at DESC
	`, categoryID.String())
<<<<<<< HEAD
=======

>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post

	for rows.Next() {
		post := &models.Post{}
<<<<<<< HEAD
		var postID, userID string
=======
		var postID string
		var userID string
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)
=======
func NewPostRepository(db *sql.DB) PostRepository {
	return &postRepository{db: db}
}

func (r *postRepository) CreatePost(post *models.Post) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	// Insert post
	_, err = tx.Exec(`
		INSERT INTO posts (id, user_id, title, content)
		VALUES (?, ?, ?, ?)
	`, post.ID.String(), post.UserID.String(), post.Title, post.Content)

	if err != nil {
		tx.Rollback()
		return err
	}

	// Insert categories
	for _, cat := range post.Categories {
		_, err := tx.Exec(`
			INSERT INTO post_categories (post_id, category_id)
			VALUES (?, ?)
		`, post.ID.String(), cat.ID.String())

		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return tx.Commit()
}

func (r *postRepository) ListAllPosts() ([]*models.Post, error) {
	rows, err := r.db.Query(`
		SELECT 
			p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON u.id = p.user_id
		ORDER BY p.created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post

	for rows.Next() {
		post := &models.Post{}
		var postID string
		var userID string
>>>>>>> 1d1acfb (feat(repository): implemented transactional post creation and multi-table data attachment)

		err := rows.Scan(
			&postID,
			&userID,
			&post.AuthorName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
		post.ID, err = uuid.FromString(postID)
		if err != nil {
			return nil, err
		}
		post.UserID, err = uuid.FromString(userID)
		if err != nil {
			return nil, err
		}
=======
		post.ID, _ = uuid.FromString(postID)
		post.UserID, _ = uuid.FromString(userID)
>>>>>>> fc6057d (refactor(repository): update UUID parsing to use FromString method and add likes/dislikes fields to Post model)
=======
		post.ID, _ = uuid.Parse(postID)
		post.UserID, _ = uuid.Parse(userID)
>>>>>>> fc3042b (refactor(repository): improve error handling and streamline post retrieval logic)
=======
		post.ID, _ = uuid.Parse(postID)
		post.UserID, _ = uuid.Parse(userID)

		_ = r.attachCategories(post)
		_ = r.attachReactions(post)
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)
=======
		post.ID, _ = uuid.Parse(postID)
		post.UserID, _ = uuid.Parse(userID)

		err = r.attachCategories(post)
		if err != nil {
			return nil, err
		}

		err = r.attachReactions(post)
		if err != nil {
			return nil, err
		}
>>>>>>> 1d1acfb (feat(repository): implemented transactional post creation and multi-table data attachment)

		posts = append(posts, post)
	}

	return posts, nil
}

<<<<<<< HEAD
func (r *postRepository) ListPostsLikedByUser(userID uuid.UUID) ([]*models.Post, error) {
	rows, err := r.db.Query(`
		SELECT 
			p.id, p.user_id, u.username, p.title, p.content, p.created_at
		FROM posts p
		JOIN users u ON u.id = p.user_id
		JOIN post_reactions pr ON pr.post_id = p.id
		WHERE pr.user_id = ? AND pr.reaction_type = 'like'
		ORDER BY p.created_at DESC
	`, userID.String())
<<<<<<< HEAD
=======

>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post

	for rows.Next() {
		post := &models.Post{}
<<<<<<< HEAD
		var postID, uid string
=======
		var postID string
		var uid string
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)

		err := rows.Scan(
			&postID,
			&uid,
			&post.AuthorName,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

<<<<<<< HEAD
<<<<<<< HEAD
<<<<<<< HEAD
		post.ID, err = uuid.FromString(postID)
		if err != nil {
			return nil, err
		}
		post.UserID, err = uuid.FromString(uid)
		if err != nil {
			return nil, err
		}
=======
		post.ID, _ = uuid.FromString(postID)
		post.UserID, _ = uuid.FromString(uid)
>>>>>>> fc6057d (refactor(repository): update UUID parsing to use FromString method and add likes/dislikes fields to Post model)
=======
		post.ID, _ = uuid.Parse(postID)
		post.UserID, _ = uuid.Parse(uid)
>>>>>>> fc3042b (refactor(repository): improve error handling and streamline post retrieval logic)
=======
		post.ID, _ = uuid.Parse(postID)
		post.UserID, _ = uuid.Parse(uid)

		_ = r.attachCategories(post)
		_ = r.attachReactions(post)
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)

		posts = append(posts, post)
	}

	return posts, nil
<<<<<<< HEAD
}

func (r *postRepository) getReactionCounts(postID uuid.UUID) (likes, dislikes int, err error) {
	err = r.db.QueryRow(`
		SELECT
			COALESCE(SUM(CASE WHEN reaction_type = 'like' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN reaction_type = 'dislike' THEN 1 ELSE 0 END), 0)
		FROM post_reactions
		WHERE post_id = ?
	`, postID.String()).Scan(&likes, &dislikes)
	return
}
=======
}
>>>>>>> 51abbdd (feat(repository): implemented filtered post retrieval methods to support user and category views)
=======
func (r *postRepository) attachReactions(post *models.Post) error {
	row := r.db.QueryRow(`
		SELECT 
			COUNT(CASE WHEN reaction_type = 'like' THEN 1 END),
			COUNT(CASE WHEN reaction_type = 'dislike' THEN 1 END)
		FROM post_reactions
		WHERE post_id = ?
	`, post.ID.String())

	return row.Scan(&post.LikeCount, &post.DislikeCount)
}
>>>>>>> 1d1acfb (feat(repository): implemented transactional post creation and multi-table data attachment)
=======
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

<<<<<<< HEAD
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

<<<<<<< HEAD
func (r *PostRepository) enrichPost(post *models.Post) error {
    rows, err := r.DB.Query(`
        SELECT c.id, c.name
        FROM categories c
        JOIN post_categories pc ON c.id = pc.category_id
        WHERE pc.post_id = ?`,
        post.ID.String(),
    )
=======
	id, err := result.LastInsertId()
>>>>>>> 4a8517b (feat(repo): implement Create and GetByID for posts)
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

<<<<<<< HEAD
<<<<<<< HEAD
    return r.DB.QueryRow(`
        SELECT
            COUNT(CASE WHEN reaction_type = 'like' THEN 1 END),
            COUNT(CASE WHEN reaction_type = 'dislike' THEN 1 END)
        FROM post_reactions
        WHERE post_id = ?`,
        post.ID.String(),
    ).Scan(&post.LikeCount, &post.DislikeCount)
}
>>>>>>> 7861cb9 (feat(repository): implemented transactional post creation and relationship mapping)
=======
=======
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

>>>>>>> d142fe3 (feat(repo): implemented UpdatePost to modify existing records by ID)
    if rowsAffected == 0 {
        return fmt.Errorf("post with id %d not found", post.ID)
    }

    return nil
<<<<<<< HEAD
<<<<<<< HEAD
}

func (s *PostService) DeletePost(id int) error {
    if id <= 0 {
        return fmt.Errorf("invalid post id")
    }

    return s.repo.DeletePost(id)
}
>>>>>>> 59b9876 (feat(repository): implemented DeletePost to remove records by ID)
=======
}
>>>>>>> d142fe3 (feat(repo): implemented UpdatePost to modify existing records by ID)
=======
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
>>>>>>> cb245df (feat(repository): implement GetAllPosts for list retrieval)
=======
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
>>>>>>> 4a8517b (feat(repo): implement Create and GetByID for posts)
