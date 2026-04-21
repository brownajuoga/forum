package model

import "time"

type User struct {
    ID           string    `json:"id"`
    Email        string    `json:"email"`
    Username     string    `json:"username"`
    PasswordHash string    `json:"-"` // Never send to client
    CreatedAt    time.Time `json:"created_at"`
}

type Session struct {
    ID        string    `json:"id"`
    UserID    string    `json:"user_id"`
    ExpiresAt time.Time `json:"expires_at"`
    CreatedAt time.Time `json:"created_at"`
}

type Post struct {
    ID        string    `json:"id"`
    UserID    string    `json:"user_id"`
    Title     string    `json:"title"`
    Content   string    `json:"content"`
    CreatedAt time.Time `json:"created_at"`
}

type Comment struct {
    ID        string    `json:"id"`
    PostID    string    `json:"post_id"`
    UserID    string    `json:"user_id"`
    ParentID  *string   `json:"parent_id,omitempty"`
    Depth     int       `json:"depth"`
    Content   string    `json:"content"`
    CreatedAt time.Time `json:"created_at"`
}

type Category struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}

type PostReaction struct {
    UserID   string `json:"user_id"`
    PostID   string `json:"post_id"`
    Reaction string `json:"reaction"` // "like" or "dislike"
}

type CommentReaction struct {
    UserID    string `json:"user_id"`
    CommentID string `json:"comment_id"`
    Reaction  string `json:"reaction"` // "like" or "dislike"
}