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
	// ":memory:" creates a temporary DB that disappears when the test is done
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	// We create the tables exactly how they look in your real app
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

	replyID, _ := uuid.NewV4()
	reply := &models.Comment{
		ID:       replyID,
		PostID:   postID,
		UserID:   userID,
		ParentID: &commentID, // This links the reply to the first comment
		Content:  "This is a nested reply",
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

	if replies[0].Content != "This is a nested reply" {
		t.Errorf("Task 4 Failed: Expected content 'This is a nested reply', got '%s'", replies[0].Content)
	}
