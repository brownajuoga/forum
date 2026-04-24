package testutils

import (
	"database/sql"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"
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

		CREATE TABLE users (
			id TEXT PRIMARY KEY,
			email TEXT,
			username TEXT,
			role TEXT,
			password_hash TEXT,
			created_at DATETIME
		);

<<<<<<< HEAD
		CREATE TABLE IF NOT EXISTS sessions (
			id         TEXT PRIMARY KEY UNIQUE,
			user_id    TEXT NOT NULL UNIQUE,
			expires_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);

		CREATE TABLE IF NOT EXISTS posts (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);

		CREATE TABLE IF NOT EXISTS categories (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL UNIQUE
		);

		CREATE TABLE IF NOT EXISTS post_categories (
			post_id TEXT NOT NULL,
			category_id TEXT NOT NULL,
			PRIMARY KEY (post_id, category_id),
			FOREIGN KEY (post_id) REFERENCES posts(id),
			FOREIGN KEY (category_id) REFERENCES categories(id)
=======
		CREATE TABLE posts (
			id TEXT PRIMARY KEY,
			user_id TEXT,
			title TEXT,
			content TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(user_id) REFERENCES users(id)
		);

		CREATE TABLE categories (
			id TEXT PRIMARY KEY,
			name TEXT
		);

		CREATE TABLE post_categories (
			post_id TEXT,
			category_id TEXT,
			FOREIGN KEY(post_id) REFERENCES posts(id),
			FOREIGN KEY(category_id) REFERENCES categories(id)
		);

		CREATE TABLE post_reactions (
			post_id TEXT,
			user_id TEXT,
			reaction_type TEXT
>>>>>>> acf5813 (feat(tests): enhance post-related tests and update test database schema)
		);
	`)
	
	if err != nil {
		t.Fatalf("failed to create test schema: %v", err)
	}

	return db
}

func NewTestUser() *models.User {
	return &models.User{
		ID:        uuid.Must(uuid.NewV4()),
		Email:     "test@example.com",
		UserName:  "testuser",
		Role:      "user",
		PassHash:  "hashed_password",
		CreatedAt: time.Now(),
	}
}

// sessions
func NewTestSession(user_id uuid.UUID) *models.Session {
	return &models.Session{
		ID:        uuid.Must(uuid.NewV4()),
		UserID:    user_id,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	}
}

func NewTestPost() models.Post {
    userID := uuid.Must(uuid.NewV4())
    return models.Post{
        ID:      uuid.Must(uuid.NewV4()),
        UserID:  userID,
        Title:   "Test Title",
        Content: "Test Content",
    }
}

// Call this before repo.CreatePost in any test
func InsertTestUser(t *testing.T, db *sql.DB, userID uuid.UUID) {
    _, err := db.Exec(`
        INSERT INTO users (id, email, username, role, password_hash, created_at)
        VALUES (?, ?, ?, ?, ?, ?)
    `, userID.String(), "test@example.com", "testuser", "user", "hashed", time.Now())
    if err != nil {
        t.Fatalf("failed to insert test user: %v", err)
    }
}