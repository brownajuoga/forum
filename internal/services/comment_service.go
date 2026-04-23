package services

import (
	"time"
	"github.com/google/uuid"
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
		ID:        uuid.New(),
		PostID:    postID,
		UserID:    userID,
		ParentID:  parentID,
		Content:   content,
		CreatedAt: time.Now(),
		Depth:     0,
	}
	return s.repo.Create(newComment)
}

func (s *CommentService) GetCommentsForPost(postID uuid.UUID) ([]*models.Comment, error) {
	return s.repo.ListCommentsByPost(postID)
}
