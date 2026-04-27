package repositories

import (
	"database/sql"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"
	_ "github.com/mattn/go-sqlite3" 
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
)

func setupTestDB(t *testing.T) *sql.DB {
	// Create an in-memory SQLite database for testing
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	// Create necessary tables for the repository to work
	schema := `
	CREATE TABLE users (id TEXT PRIMARY KEY, username TEXT);
	CREATE TABLE comments (
		id TEXT PRIMARY KEY,
		post_id TEXT,
		user_id TEXT,
		parent_id TEXT,
		content TEXT,
		depth INTEGER,
		created_at DATETIME
	);`
	
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("failed to create schema: %v", err)
	}
	return db
}

func TestCommentRepository(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewCommentRepository(db)

	// Setup: Create a dummy user so the JOIN has something to find
	userID, _ := uuid.NewV4()
	db.Exec("INSERT INTO users (id, username) VALUES (?, ?)", userID.String(), "test_user")

	postID, _ := uuid.NewV4()
	commentID, _ := uuid.NewV4()

	// 1. Test Task 2: Create
	newComment := &models.Comment{
		ID:        commentID,
		PostID:    postID,
		UserID:    userID,
		Content:   "Hello World",
		CreatedAt: time.Now(),
	}

	if err := repo.Create(newComment); err != nil {
		t.Fatalf("Task 2 Failed: Create error: %v", err)
	}

	// 2. Test Task 3: ListCommentsByPost (Checks the JOIN with Users table)
	comments, err := repo.ListCommentsByPost(postID)
	if err != nil {
		t.Fatalf("Task 3 Failed: List error: %v", err)
	}

	if len(comments) == 0 {
		t.Fatal("Task 3 Failed: No comments returned")
	}

	if comments[0].AuthorName != "test_user" {
		t.Errorf("Task 3 Failed: Expected author 'test_user', got '%s'", comments[0].AuthorName)
	}

	// 3. Test Task 4: ListCommentReplies (Checks parent/child relationship)
	replyID, _ := uuid.NewV4()
	reply := &models.Comment{
		ID:       replyID,
		PostID:   postID,
		UserID:   userID,
		ParentID: &commentID, // Link to first comment
		Content:  "This is a reply",
	}
	
	if err := repo.Create(reply); err != nil {
		t.Fatalf("Task 4 Failed: Could not create reply: %v", err)
	}

	replies, err := repo.ListCommentReplies(commentID)
	if err != nil {
		t.Fatalf("Task 4 Failed: ListCommentReplies error: %v", err)
	}

	if len(replies) != 1 {
		t.Errorf("Task 4 Failed: Expected 1 reply, got %d", len(replies))
	}

	if replies[0].Content != "This is a reply" {
		t.Errorf("Task 4 Failed: Expected content 'This is a reply', got '%s'", replies[0].Content)
	}
}
