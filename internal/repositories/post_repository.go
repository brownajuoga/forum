package repositories

import (
	"database/sql"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"

	"github.com/google/uuid"
)

type postRepository struct {
	db *sql.DB
}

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

		posts = append(posts, post)
	}

	return posts, nil
}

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