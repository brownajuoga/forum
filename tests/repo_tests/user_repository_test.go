package repositories_test

import (
	"database/sql"
	"testing"

	"github.com/gofrs/uuid/v5"
	_ "github.com/mattn/go-sqlite3"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils/test_utils"
)

func TestCreateUser(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)
	user := testutils.NewTestUser()

	err := repo.CreateUser(user)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)
	user := testutils.NewTestUser()

	_ = repo.CreateUser(user)

	duplicate := testutils.NewTestUser()
	duplicate.ID = uuid.Must(uuid.NewV4())
	duplicate.UserName = "differentuser"

	err := repo.CreateUser(duplicate)
	if err == nil {
		t.Fatal("expected error for duplicate email, got nil")
	}
}

func TestGetUserByEmail(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)
	user := testutils.NewTestUser()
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
	db := testutils.SetupTestDB(t)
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
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)
	user := testutils.NewTestUser()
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
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)

	_, err := repo.GetUserByID(uuid.Must(uuid.NewV4()))
	if err == nil {
		t.Fatal("expected error for missing user, got nil")
	}
	if err != sql.ErrNoRows {
		t.Errorf("expected sql.ErrNoRows, got: %v", err)
	}
}

func TestDeleteUser(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewUserRepo(db)
	user := testutils.NewTestUser()
	_ = repo.CreateUser(user)

	err := repo.DeleteUser(user.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
