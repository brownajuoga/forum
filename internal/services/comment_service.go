package services

import (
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
	depth := 0
	if parentID != nil {
		parentComment, err := s.repo.GetCommentByID(*parentID)
		if err != nil {
			return err
		}
		depth = parentComment.Depth + 1
	}

	newComment := &models.Comment{
		ID:        uuid.Must(uuid.NewV4()),
		PostID:    postID,
		UserID:    userID,
		ParentID:  parentID,
		Content:   content,
		CreatedAt: time.Now(),
		Depth:     depth,
	}
	return s.repo.Create(newComment)
}

// New method to get replies for a comment
func (s *CommentService) GetReplies(parentID uuid.UUID) ([]*models.Comment, error) {
	return s.repo.ListCommentReplies(parentID)
}

func (s *CommentService) GetCommentsForPost(postID uuid.UUID) ([]*models.Comment, error) {
	// Get all top-level comments
	topLevel, err := s.repo.ListCommentsByPost(postID)
	if err != nil {
		return nil, err
	}

	// Build the nested comment tree by fetching replies for each comment
	var buildTree func(comments []*models.Comment) error
	buildTree = func(comments []*models.Comment) error {
		for _, comment := range comments {
			replies, err := s.repo.ListCommentReplies(comment.ID)
			if err != nil {
				return err
			}
			comment.Replies = replies
			if len(replies) > 0 {
				if err := buildTree(replies); err != nil {
					return err
				}
			}
		}
		return nil
	}

	if err := buildTree(topLevel); err != nil {
		return nil, err
	}

	return topLevel, nil
}
