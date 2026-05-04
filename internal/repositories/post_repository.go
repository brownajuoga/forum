package repositories

import (
	"database/sql"

	"errors"

	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"

	"github.com/gofrs/uuid/v5"
)

type postRepository struct {
	db *sql.DB
}

func NewPostRepo(db *sql.DB) *postRepository {
	return &postRepository{db: db}
}

func (r *postRepository) DB() *sql.DB {
	return r.db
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
	var postID, userID string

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
	if err != nil {
		return nil, err
	}

	post.ID, err = uuid.FromString(postID)
	if err != nil {
		return nil, err
	}

	post.UserID, err = uuid.FromString(userID)
	if err != nil {
		return nil, err
	}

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
		cat.ID, err = uuid.FromString(catID)
		if err != nil {
			return nil, err
		}
		post.Categories = append(post.Categories, cat)
	}

	post.LikeCount, post.DislikeCount, err = r.getReactionCounts(post.ID)
	if err != nil {
		return nil, err
	}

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

		post.ID, err = uuid.FromString(postID)
		if err != nil {
			return nil, err
		}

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
		if err != nil {
			return nil, err
		}
		for catRows.Next() {
			var cat models.Category
			var catID string
			if err := catRows.Scan(&catID, &cat.Name); err != nil {
				catRows.Close()
				return nil, err
			}
			cat.ID, _ = uuid.FromString(catID)
			post.Categories = append(post.Categories, cat)
		}
		catRows.Close()

		// Reactions
		post.LikeCount, post.DislikeCount, err = r.getReactionCounts(post.ID)
		if err != nil {
			return nil, err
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
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post

	for rows.Next() {
		post := &models.Post{}
		var postID, uid string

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

		post.ID, err = uuid.FromString(postID)
		if err != nil {
			return nil, err
		}
		post.UserID, err = uuid.FromString(uid)
		if err != nil {
			return nil, err
		}

		post.LikeCount, post.DislikeCount, err = r.getReactionCounts(post.ID)
		if err != nil {
			return nil, err
		}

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

		post.ID, err = uuid.FromString(postID)
		if err != nil {
			return nil, err
		}
		post.UserID, err = uuid.FromString(userID)
		if err != nil {
			return nil, err
		}

		post.LikeCount, post.DislikeCount, err = r.getReactionCounts(post.ID)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	return posts, nil
}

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
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []*models.Post

	for rows.Next() {
		post := &models.Post{}
		var postID, uid string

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

		post.ID, err = uuid.FromString(postID)
		if err != nil {
			return nil, err
		}
		post.UserID, err = uuid.FromString(uid)
		if err != nil {
			return nil, err
		}

		post.LikeCount, post.DislikeCount, err = r.getReactionCounts(post.ID)
		if err != nil {
			return nil, err
		}

		posts = append(posts, post)
	}

	return posts, nil
}

// UpdatePost allows a user to update their own post's title and content.
// It checks that the post exists and belongs to the user before updating.
func (r *postRepository) UpdatePost(post *models.Post) error {
	result, err := r.db.Exec(`
        UPDATE posts
        SET title = ?, content = ?
        WHERE id = ? AND user_id = ?
    `, post.Title, post.Content, post.ID.String(), post.UserID.String())
	if err != nil {
		return err
	}

	// Checks that the post exists and belongs to the user by verifying that a row was actually updated
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 { // No rows updated means either post doesn't exist or user doesn't own it
		return errors.New("post not found or you do not have permission to edit it")
	}

	return nil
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

func (r *postRepository) DeletePost(id uuid.UUID) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	//soft-delete the post by setting delete_at timestamp
	_, err = tx.Exec(`
		DELETE FROM posts WHERE id = ?
	`, id.String())
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}
