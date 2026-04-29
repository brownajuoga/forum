package repositories

import (
	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
)

type UserRepository interface {
	CreateUser(user *models.User) error
	GetUserByEmail(email string) (*models.User, error)
	GetUserByID(id uuid.UUID) (*models.User, error)
	DeleteUser(id uuid.UUID) error
}

type SessionRepository interface {
	CreateSession(session *models.Session) error
	GetSessionByID(id uuid.UUID) (*models.Session, error)
	DeleteSession(id uuid.UUID) error
}

type PostRepository interface {
	CreatePost(post *models.Post) error
	GetPostByID(id uuid.UUID) (*models.Post, error)
	ListAllPosts() ([]*models.Post, error)
	ListPostsByCategory(categoryID uuid.UUID) ([]*models.Post, error)
	ListPostsByUser(userID uuid.UUID) ([]*models.Post, error)
	ListPostsLikedByUser(userID uuid.UUID) ([]*models.Post, error)
	UpdatePost(post *models.Post) error
	DeletePost(id uuid.UUID) error
}

type CommentRepository interface {
	Create(comment *models.Comment) error
	ListCommentsByPost(postID uuid.UUID) ([]*models.Comment, error)
	ListCommentReplies(parentID uuid.UUID) ([]*models.Comment, error)
	DeleteSubtree(commentID string) error
	GetCommentByID(id uuid.UUID) (*models.Comment, error)
}

type CategoryRepository interface {
	ListAllCategories() ([]*models.Category, error)
	GetCategoryByID(id uuid.UUID) (*models.Category, error)
	CreateCategory(name string) (*models.Category, error)
	AddCategoryToPost(postID, categoryID uuid.UUID) error
	GetCategoriesByPost(postID uuid.UUID) ([]*models.Category, error)
}

type ReactionRepository interface {
	MakePostReaction(reaction *models.PostReaction) error
	MakeCommentReaction(reaction *models.CommentReaction) error
	GetPostReactionCounts(postID uuid.UUID) (likes, dislikes int, err error)
	GetCommentReactionCounts(commentID uuid.UUID) (likes, dislikes int, err error)
	GetPostReaction(userID, postID uuid.UUID) (models.ReactionType, error)
	RemovePostReaction(userID, postID uuid.UUID) error
	GetCommentReaction(userID, commentID uuid.UUID) (models.ReactionType, error)
	RemoveCommentReaction(userID, commentID uuid.UUID) error
}
