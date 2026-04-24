package repositories

import (

	"database/sql"
	db "learn.zone01kisumu.ke/git/aabrown/forum/internal/database"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"


	"github.com/gofrs/uuid"
)

// Concrete implementation
type reactionRepository struct{}

// Constructor
func NewReactionRepository() ReactionRepository {
	return &reactionRepository{}
}
//==============
//post reactions
//==============
// MakePostReaction inserts or updates a user's reaction to a post
func (r *reactionRepository) MakePostReaction(reaction *models.PostReaction) error {
	var existing string

	err := db.DB.QueryRow(
		"SELECT reaction_type FROM post_reactions WHERE user_id = ? AND post_id = ?",
		reaction.UserID.String(),
		reaction.PostID.String(),
	).Scan(&existing)

	// No existing reaction → INSERT
	if err == sql.ErrNoRows {
		_, err := db.DB.Exec(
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
		_, err := db.DB.Exec(
			"DELETE FROM post_reactions WHERE user_id = ? AND post_id = ?",
			reaction.UserID.String(),
			reaction.PostID.String(),
		)
		return err
	}

	// Different reaction → UPDATE
	_, err = db.DB.Exec(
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

	err = db.DB.QueryRow(query, postID.String()).Scan(&likes, &dislikes)
	return
}

//Delete post reaction from database
func (r *reactionRepository) RemovePostReaction(userID, postID uuid.UUID) error {
	_, err := db.DB.Exec(
		"DELETE FROM post_reactions WHERE user_id = ? AND post_id = ?",
		userID.String(),
		postID.String(),
	)
	return err
}


func (r *reactionRepository) GetPostReaction(userID, postID uuid.UUID) (models.ReactionType, error) {
	var reaction string

	err := db.DB.QueryRow(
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

//===================
//comment reactions
//===================
// MakeCommentReaction inserts or updates a user's reaction to a comment.
func (r *reactionRepository) MakeCommentReaction(reaction *models.CommentReaction) error {
	query := `
		INSERT INTO comment_reactions (user_id, comment_id, reaction_type)
		VALUES (?, ?, ?)
		ON CONFLICT(user_id, comment_id)
		DO UPDATE SET reaction_type = excluded.reaction_type
	`

	_, err := db.DB.Exec(
		query,
		reaction.UserID.String(),
		reaction.CommentID.String(),
		reaction.ReactionType,
	)

	return err
}


func (r *reactionRepository) GetCommentReaction(userID, commentID uuid.UUID) (models.ReactionType, error) {
	var reaction string

	err := db.DB.QueryRow(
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

	err = db.DB.QueryRow(query, commentID.String()).Scan(&likes, &dislikes)
	return
}

// removes a comments reaction
func (r *reactionRepository) RemoveCommentReaction(userID, commentID uuid.UUID) error {
	_, err := db.DB.Exec(
		"DELETE FROM comment_reactions WHERE user_id = ? AND comment_id = ?",
		userID.String(),
		commentID.String(),
	)
	return err
}

