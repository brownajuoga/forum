package repositories_test

import (
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils/test_utils"
)

func TestCategoryRepository_CreateAndListCategories(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewCategoryRepository(db)

	created, err := repo.(*repositories.CategoryRepositoryImpl).CreateCategory("General")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if created.Name != "General" {
		t.Fatalf("expected category name General, got %s", created.Name)
	}

	categories, err := repo.ListAllCategories()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(categories) != 1 {
		t.Fatalf("expected 1 category, got %d", len(categories))
	}

	if categories[0].Name != "General" {
		t.Fatalf("expected listed category General, got %s", categories[0].Name)
	}
}

func TestCategoryRepository_GetCategoryByID(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewCategoryRepository(db)
	created, err := repo.(*repositories.CategoryRepositoryImpl).CreateCategory("Tech")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	found, err := repo.GetCategoryByID(created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found == nil {
		t.Fatal("expected category, got nil")
	}

	if found.ID != created.ID {
		t.Fatalf("expected id %s, got %s", created.ID, found.ID)
	}
}

func TestCategoryRepository_AddCategoryToPostAndGetCategoriesByPost(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	userRepo := repositories.NewUserRepo(db)
	user := testutils.NewTestUser()
	if err := userRepo.CreateUser(user); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	postID := uuid.Must(uuid.NewV4())
	_, err := db.Exec(
		"INSERT INTO posts (id, user_id, title, content, created_at) VALUES (?, ?, ?, ?, ?)",
		postID.String(),
		user.ID.String(),
		"hello",
		"world",
		time.Now(),
	)
	if err != nil {
		t.Fatalf("expected no error inserting post, got %v", err)
	}

	repo := repositories.NewCategoryRepository(db)
	created, err := repo.(*repositories.CategoryRepositoryImpl).CreateCategory("Feedback")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if err := repo.(*repositories.CategoryRepositoryImpl).AddCategoryToPost(postID, created.ID); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	categories, err := repo.(*repositories.CategoryRepositoryImpl).GetCategoriesByPost(postID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(categories) != 1 {
		t.Fatalf("expected 1 category, got %d", len(categories))
	}

	if categories[0].ID != created.ID {
		t.Fatalf("expected category id %s, got %s", created.ID, categories[0].ID)
	}
}
