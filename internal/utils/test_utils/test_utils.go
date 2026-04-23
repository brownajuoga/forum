package testutils

import (
	"database/sql"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

// user
func SetupTestDB(t *testing.T) *sql.DB {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("failed to open test db: %v", err)
	}

	_, err = db.Exec(`
		PRAGMA foreign_keys = ON;

		CREATE TABLE IF NOT EXISTS users (
			id            TEXT PRIMARY KEY,
			email         TEXT NOT NULL UNIQUE,
			username      TEXT NOT NULL UNIQUE,
			role          TEXT NOT NULL DEFAULT 'user',
			password_hash TEXT NOT NULL,
			created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		
	`)
	if err != nil {
		t.Fatalf("failed to create test schema: %v", err)
	}

	return db
}

func NewTestUser() *models.User {
	return &models.User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		UserName:  "testuser",
		Role:      "user",
		PassHash:  "hashed_password",
		CreatedAt: time.Now(),
	}
}

// sessions
func NewTestSession() *models.User {
	return &models.User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		UserName:  "testuser",
		Role:      "user",
		PassHash:  "hashed_password",
		CreatedAt: time.Now(),
	}
}
