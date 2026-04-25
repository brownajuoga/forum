package repositories

import (
	"database/sql"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"

	"github.com/gofrs/uuid/v5"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateUser(user *models.User) error {
	_, err := r.db.Exec(
		"INSERT INTO users (id, email, username, role, password_hash, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		user.ID.String(),
		user.Email,
		user.UserName,
		user.Role,
		user.PassHash,
		user.CreatedAt,
	)
	return err
}

func (r *userRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	var id string

	err := r.db.QueryRow(
		"SELECT id, email, username, role, password_hash, created_at FROM users WHERE email = ?",
		email,
	).Scan(&id, &user.Email, &user.UserName, &user.Role, &user.PassHash, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	user.ID, err = uuid.FromString(id)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) GetUserByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	var userID string

	err := r.db.QueryRow(
		"SELECT id, email, username, role, password_hash, created_at FROM users WHERE id = ?",
		id.String(),
	).Scan(&userID, &user.Email, &user.UserName, &user.Role, &user.PassHash, &user.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	user.ID, err = uuid.FromString(userID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// Concrete implementation
type reactionRepository struct {
	db *sql.DB
}

// Constructor
func NewReactionRepository(db *sql.DB) ReactionRepository {
	return &reactionRepository{db: db}
}

// ==============
// post reactions
// ==============
// MakePostReaction inserts or updates a user's reaction to a post
func (r *reactionRepository) MakePostReaction(reaction *models.PostReaction) error {
	var existing string

	err := r.db.QueryRow(
		"SELECT reaction_type FROM post_reactions WHERE user_id = ? AND post_id = ?",
		reaction.UserID.String(),
		reaction.PostID.String(),
	).Scan(&existing)

	// No existing reaction → INSERT
	if err == sql.ErrNoRows {
		_, err := r.db.Exec(
			"INSERT INTO post_reactions (user_id, post_id, reaction_type) VALUES (?, ?, ?)",
			reaction.UserID.String(),
			reaction.PostID.String(),
			reaction.ReactionType,
		)
		return err
	}

	if err != nil {
		return err
	}

	// Same reaction → UNDO (DELETE)
	if existing == string(reaction.ReactionType) {
		_, err := r.db.Exec(
			"DELETE FROM post_reactions WHERE user_id = ? AND post_id = ?",
			reaction.UserID.String(),
			reaction.PostID.String(),
		)
		return err
	}

	// Different reaction → UPDATE
	_, err = r.db.Exec(
		"UPDATE post_reactions SET reaction_type = ? WHERE user_id = ? AND post_id = ?",
		reaction.ReactionType,
		reaction.UserID.String(),
		reaction.PostID.String(),
	)

	return err
}

// GetPostReactionCounts returns total likes and dislikes for a post.
func (r *reactionRepository) GetPostReactionCounts(postID uuid.UUID) (likes, dislikes int, err error) {
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN reaction_type = 'like' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN reaction_type = 'dislike' THEN 1 ELSE 0 END), 0)
		FROM post_reactions
		WHERE post_id = ?
	`

	err = r.db.QueryRow(query, postID.String()).Scan(&likes, &dislikes)
	return
}

// Delete post reaction from database
func (r *reactionRepository) RemovePostReaction(userID, postID uuid.UUID) error {
	_, err := r.db.Exec(
		"DELETE FROM post_reactions WHERE user_id = ? AND post_id = ?",
		userID.String(),
		postID.String(),
	)
	return err
}

func (r *reactionRepository) GetPostReaction(userID, postID uuid.UUID) (models.ReactionType, error) {
	var reaction string

	err := r.db.QueryRow(
		"SELECT reaction_type FROM post_reactions WHERE user_id = ? AND post_id = ?",
		userID.String(),
		postID.String(),
	).Scan(&reaction)

	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	return models.ReactionType(reaction), nil
}

// ===================
// comment reactions
// ===================
// MakeCommentReaction inserts or updates a user's reaction to a comment.
func (r *reactionRepository) MakeCommentReaction(reaction *models.CommentReaction) error {
	query := `
		INSERT INTO comment_reactions (user_id, comment_id, reaction_type)
		VALUES (?, ?, ?)
		ON CONFLICT(user_id, comment_id)
		DO UPDATE SET reaction_type = excluded.reaction_type
	`

	_, err := r.db.Exec(
		query,
		reaction.UserID.String(),
		reaction.CommentID.String(),
		reaction.ReactionType,
	)

	return err
}

func (r *reactionRepository) GetCommentReaction(userID, commentID uuid.UUID) (models.ReactionType, error) {
	var reaction string

	err := r.db.QueryRow(
		"SELECT reaction_type FROM comment_reactions WHERE user_id = ? AND comment_id = ?",
		userID.String(),
		commentID.String(),
	).Scan(&reaction)

	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}

	return models.ReactionType(reaction), nil
}

// GetCommentReactionCounts returns total likes and dislikes for a comment.
func (r *reactionRepository) GetCommentReactionCounts(commentID uuid.UUID) (likes, dislikes int, err error) {
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN reaction_type = 'like' THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN reaction_type = 'dislike' THEN 1 ELSE 0 END), 0)
		FROM comment_reactions
		WHERE comment_id = ?
	`

	err = r.db.QueryRow(query, commentID.String()).Scan(&likes, &dislikes)
	return
}

// removes a comments reaction
func (r *reactionRepository) RemoveCommentReaction(userID, commentID uuid.UUID) error {
	_, err := r.db.Exec(
		"DELETE FROM comment_reactions WHERE user_id = ? AND comment_id = ?",
		userID.String(),
		commentID.String(),
	)
	return err
}
