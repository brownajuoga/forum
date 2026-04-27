package services

import (
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"

	"github.com/gofrs/uuid/v5"
)

type ReactionService struct {
	reactionRepo repositories.ReactionRepository
}

func NewReactionService(reactionRepo repositories.ReactionRepository) *ReactionService {
	return &ReactionService{reactionRepo: reactionRepo}
}

// ---------- Post Reactions ----------

// SetPostReaction toggles a post reaction.
// - If the same reaction already exists, it removes it (undo).
// - If a different reaction exists, it updates to the new one.
// - If no reaction exists, it inserts the new one.
func (s *ReactionService) SetPostReaction(userID, postID uuid.UUID, reaction models.ReactionType) error {
	reactionObj := &models.PostReaction{
		UserID:       userID,
		PostID:       postID,
		ReactionType: reaction,
	}
	return s.reactionRepo.MakePostReaction(reactionObj)
}

// RemovePostReaction explicitly deletes any reaction from a user to a post.
func (s *ReactionService) RemovePostReaction(userID, postID uuid.UUID) error {
	return s.reactionRepo.RemovePostReaction(userID, postID)
}

// GetPostReactionCounts returns like and dislike counts for a post.
func (s *ReactionService) GetPostReactionCounts(postID uuid.UUID) (likes, dislikes int, err error) {
	return s.reactionRepo.GetPostReactionCounts(postID)
}

// ---------- Comment Reactions ----------

// SetCommentReaction toggles a comment reaction.
// Because the repository's MakeCommentReaction only upserts (no delete on same reaction),
// we implement the toggle logic manually.
func (s *ReactionService) SetCommentReaction(userID, commentID uuid.UUID, reaction models.ReactionType) error {
	// Get current reaction
	existingReaction, err := s.reactionRepo.GetCommentReaction(userID, commentID)
	if err != nil {
		return err
	}

	// If the same reaction already exists -> remove it (undo)
	if existingReaction == reaction {
		return s.reactionRepo.RemoveCommentReaction(userID, commentID)
	}

	// Otherwise insert or update (upsert)
	reactionObj := &models.CommentReaction{
		UserID:       userID,
		CommentID:    commentID,
		ReactionType: reaction,
	}
	return s.reactionRepo.MakeCommentReaction(reactionObj)
}

// RemoveCommentReaction explicitly deletes any reaction from a user to a comment.
func (s *ReactionService) RemoveCommentReaction(userID, commentID uuid.UUID) error {
	return s.reactionRepo.RemoveCommentReaction(userID, commentID)
}

// GetCommentReactionCounts returns like and dislike counts for a comment.
func (s *ReactionService) GetCommentReactionCounts(commentID uuid.UUID) (likes, dislikes int, err error) {
	return s.reactionRepo.GetCommentReactionCounts(commentID)
}
