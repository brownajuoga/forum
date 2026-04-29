package services

import (
	"errors"
	"time"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
)

type CommentService struct {
	repo repositories.CommentRepository
}

func NewCommentService(repo repositories.CommentRepository) *CommentService {
	return &CommentService{repo: repo}
}

func (s *CommentService) AddComment(content string, postID, userID uuid.UUID, parentID *uuid.UUID) error {
	newComment := &models.Comment{
		ID:        uuid.Must(uuid.NewV4()),
		PostID:    postID,
		UserID:    userID,
		ParentID:  parentID,
		Content:   content,
		CreatedAt: time.Now(),
		Depth:     0,
	}
	return s.repo.Create(newComment)
}

// New method to get replies for a comment
func (s *CommentService) GetReplies(parentID uuid.UUID) ([]*models.Comment, error) {
	return s.repo.ListCommentReplies(parentID)
}

func (s *CommentService) GetCommentsForPost(postID uuid.UUID) ([]*models.Comment, error) {
	return s.repo.ListCommentsByPost(postID)
}

func (s *CommentService) DeleteComment(commentID, requestingUserID uuid.UUID, postAuthorID uuid.UUID) error {
	if commentID == uuid.Nil {
		return errors.New("invalid comment id")
	}

	comment, err := s.repo.GetCommentByID(commentID)
	if err != nil {
		return err
	}

	// only the comment author or the post author can delete the comment
	if comment.UserID != requestingUserID && postAuthorID != requestingUserID {
		return errors.New("unauthorized: you cannot delete this comment")
	}

	return s.repo.DeleteSubtree(commentID.String())
}