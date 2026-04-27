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
