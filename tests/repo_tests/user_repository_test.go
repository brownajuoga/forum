package repositories_test

import (
	"testing"
	"database/sql"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
)

func setupTestDB(t *testing.T) *sql.DB {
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

func newTestUser() *models.User {
	return &models.User{
		ID:        uuid.New(),
		Email:     "test@example.com",
		UserName:  "testuser",
		Role:      "user",
		PassHash:  "hashed_password",
		CreatedAt: time.Now(),
	}
}

func TestCreateUser(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)
	user := newTestUser()

	err := repo.CreateUser(user)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)
	user := newTestUser()

	_ = repo.CreateUser(user)

	duplicate := newTestUser()
	duplicate.ID = uuid.New()
	duplicate.UserName = "differentuser"

	err := repo.CreateUser(duplicate)
	if err == nil {
		t.Fatal("expected error for duplicate email, got nil")
	}
}

func TestGetUserByEmail(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)
	user := newTestUser()
	_ = repo.CreateUser(user)

	found, err := repo.GetUserByEmail(user.Email)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if found.Email != user.Email {
		t.Errorf("expected email %s, got %s", user.Email, found.Email)
	}
	if found.UserName != user.UserName {
		t.Errorf("expected username %s, got %s", user.UserName, found.UserName)
	}
}

func TestGetUserByEmail_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)

	_, err := repo.GetUserByEmail("ghost@example.com")
	if err == nil {
		t.Fatal("expected error for missing user, got nil")
	}
	if err != sql.ErrNoRows {
		t.Errorf("expected sql.ErrNoRows, got: %v", err)
	}
}

func TestGetUserByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)
	user := newTestUser()
	_ = repo.CreateUser(user)

	found, err := repo.GetUserByID(user.ID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if found.ID != user.ID {
		t.Errorf("expected id %s, got %s", user.ID, found.ID)
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)

	_, err := repo.GetUserByID(uuid.New())
	if err == nil {
		t.Fatal("expected error for missing user, got nil")
	}
	if err != sql.ErrNoRows {
		t.Errorf("expected sql.ErrNoRows, got: %v", err)
	}
}

func TestDeleteUser(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)
	user := newTestUser()
	_ = repo.CreateUser(user)

	err := repo.DeleteUser(user.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}