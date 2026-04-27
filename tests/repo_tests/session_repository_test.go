package repositories_test

import (
	// "database/sql"
	"testing"

	// "github.com/gofrs/uuid/v5"
	_ "github.com/mattn/go-sqlite3"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils/test_utils"
)

func TestSessionRepo(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	session_repo := repositories.NewSessionRepo(db)
	user_repo := repositories.NewUserRepo(db)
	
	user := testutils.NewTestUser()
	err := user_repo.CreateUser(user)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	session := testutils.NewTestSession(user.ID)

	t.Run("Create session", func(t *testing.T) {
		err = session_repo.CreateSession(&session)
		if err != nil {	
			t.Fatalf("expected no err, got %v", err)
		}
	})
	
	t.Run("Get session by ID", func(t *testing.T) {
		_, err := session_repo.GetSessionByID(session.ID)
		if err != nil {
			t.Fatalf("expected no err, got %v", err)
		}
	})

	t.Run("Delete session", func(t *testing.T) {
		err := session_repo.DeleteSession(session.ID)
		if err != nil {
			t.Fatalf("expected no err, got %v", err)
		}
	})

}
