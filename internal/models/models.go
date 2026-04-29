package models

import (
	"time"

	"github.com/gofrs/uuid/v5"
)

type User struct {
	ID        uuid.UUID `db:"id" json:"id"`
	Email     string    `db:"email" json:"email"`
	UserName  string    `db:"username" json:"user_name"`
	Role      string    `db:"role" json:"role"`
	PassHash  string    `db:"password_hash" json:"pass_hash"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Session struct {
	ID        uuid.UUID `db:"id" json:"id"`
	UserID    uuid.UUID `db:"user_id" json:"user_id"`
	ExpiresAt time.Time `db:"expires_at" json:"expires_at"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Post struct {
	ID         uuid.UUID `db:"id" json:"id"`
	UserID     uuid.UUID `db:"user_id" json:"user_id"`
	AuthorName string    `db:"author_name" json:"author_name"`
	Title      string    `db:"title" json:"title"`
	Content    string    `db:"content" json:"content"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`

	Categories   []Category `db:"-" json:"categories"`
	LikeCount    int        `db:"-" json:"like_count"`
	DislikeCount int        `db:"-" json:"dislike_count"`
	DeleteAt     *time.Time `db:"delete_at" json:"delete_at,omitempty"`
}

type Comment struct {
	ID         uuid.UUID  `db:"id" json:"id"`
	PostID     uuid.UUID  `db:"post_id" json:"post_id"`
	UserID     uuid.UUID  `db:"user_id" json:"user_id"`
	AuthorName string     `db:"author_name" json:"author_name"`
	ParentID   *uuid.UUID `db:"parent_id" json:"parent_id"`
	Depth      int        `db:"depth" json:"depth"`
	Content    string     `db:"content" json:"content"`
	CreatedAt  time.Time  `db:"created_at" json:"created_at"`

	Replies         []*Comment `db:"-" json:"replies,omitempty"`
	LikeCount       int        `db:"-" json:"like_count"`
	DislikeCount    int        `db:"-" json:"dislike_count"`
	IsAuthenticated bool       `db:"-" json:"is_authenticated"`
	DeleteAt        *time.Time `db:"delete_at" json:"delete_at,omitempty"`
}

type PostCategory struct {
	PostID     uuid.UUID `db:"post_id" json:"post_id"`
	CategoryID uuid.UUID `db:"category_id" json:"category_id"`
}

type Category struct {
	ID   uuid.UUID `db:"id" json:"id"`
	Name string    `db:"name" json:"name"`
}

type ReactionType string

const (
	Like    ReactionType = "like"
	Dislike ReactionType = "dislike"
)

type PostReaction struct {
	UserID       uuid.UUID    `db:"user_id" json:"user_id"`
	PostID       uuid.UUID    `db:"post_id" json:"post_id"`
	ReactionType ReactionType `db:"reaction_type" json:"reaction_type"`
}

type CommentReaction struct {
	UserID       uuid.UUID    `db:"user_id" json:"user_id"`
	CommentID    uuid.UUID    `db:"comment_id" json:"comment_id"`
	ReactionType ReactionType `db:"reaction_type" json:"reaction_type"`
}
