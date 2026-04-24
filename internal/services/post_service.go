package services

import (
	"errors"
	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
<<<<<<< HEAD
=======
	"github.com/gofrs/uuid/v5"
>>>>>>> 7eab44f (chore(repository): update UUID package from google/uuid to gofrs/uuid)
)

type PostService struct {
	repo repositories.PostRepository
}

func NewPostService(repo repositories.PostRepository) *PostService {
	return &PostService{repo: repo}
}

func (s *PostService) CreatePost(post *models.Post) error {
	if post.Title == "" {
		return errors.New("title cannot be empty")
	}

	if post.Content == "" {
		return errors.New("content cannot be empty")
	}

	if post.UserID == uuid.Nil {
		return errors.New("user is required")
	}

	return s.repo.CreatePost(post)
}

func (s *PostService) GetPostByID(id uuid.UUID) (*models.Post, error) {
	if id == uuid.Nil {
		return nil, errors.New("invalid post id")
	}

	return s.repo.GetPostByID(id)
}

func (s *PostService) ListAllPosts() ([]*models.Post, error) {
	return s.repo.ListAllPosts()
}

func (s *PostService) ListPostsByUser(userID uuid.UUID) ([]*models.Post, error) {
	if userID == uuid.Nil {
		return nil, errors.New("invalid user id")
	}

	return s.repo.ListPostsByUser(userID)
}

func (s *PostService) ListPostsByCategory(categoryID uuid.UUID) ([]*models.Post, error) {
	if categoryID == uuid.Nil {
		return nil, errors.New("invalid category id")
	}

	return s.repo.ListPostsByCategory(categoryID)
}

func (s *PostService) ListPostsLikedByUser(userID uuid.UUID) ([]*models.Post, error) {
	if userID == uuid.Nil {
		return nil, errors.New("invalid user id")
	}

	return s.repo.ListPostsLikedByUser(userID)
}
