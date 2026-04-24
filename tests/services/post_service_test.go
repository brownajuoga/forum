package services_test

import (
	"testing"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils/test_utils"
)

func TestCreatePost(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	service := services.NewPostService(repo)

	post := testutils.NewTestPost()
	err := service.CreatePost(&post)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestGetPostByID(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	service := services.NewPostService(repo)

	post := testutils.NewTestPost()
	_ = service.CreatePost(&post)

	found, err := service.GetPostByID(post.ID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if found.ID != post.ID {
		t.Errorf("expected post ID %s, got %s", post.ID, found.ID)
	}
	if found.Title != post.Title {
		t.Errorf("expected title %s, got %s", post.Title, found.Title)
	}
	if found.Content != post.Content {
		t.Errorf("expected content %s, got %s", post.Content, found.Content)
	}
}

func TestListAllPosts(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	service := services.NewPostService(repo)

	post1 := testutils.NewTestPost()
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"

	_ = service.CreatePost(&post1)
	_ = service.CreatePost(&post2)

	posts, err := service.ListAllPosts()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(posts) != 2 {
		t.Errorf("expected 2 posts, got %d", len(posts))
	}
}

func TestListPostsByCategory(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	service := services.NewPostService(repo)

	categoryID := uuid.Must(uuid.NewV4())
	post1 := testutils.NewTestPost()
	post1.Categories = []models.Category{{ID: categoryID}}
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"
	post2.Categories = []models.Category{{ID: categoryID}}

	_ = service.CreatePost(&post1)
	_ = service.CreatePost(&post2)

	posts, err := service.ListPostsByCategory(categoryID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(posts) != 2 {
		t.Errorf("expected 2 posts for category, got %d", len(posts))
	}
}

func TestListPostsByUser(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	service := services.NewPostService(repo)

	userID := uuid.Must(uuid.NewV4())
	post1 := testutils.NewTestPost()
	post1.UserID = userID
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"
	post2.UserID = userID

	_ = service.CreatePost(&post1)
	_ = service.CreatePost(&post2)

	posts, err := service.ListPostsByUser(userID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(posts) != 2 {
		t.Errorf("expected 2 posts for user, got %d", len(posts))
	}
}

func TestListPostsLikedByUser(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	service := services.NewPostService(repo)

	userID := uuid.Must(uuid.NewV4())
	post1 := testutils.NewTestPost()
	post1.ID = uuid.Must(uuid.NewV4())
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"

	_ = service.CreatePost(&post1)
	_ = service.CreatePost(&post2)

	// Simulate user liking post1
	err := repo.DB().QueryRow(`
    INSERT INTO post_likes (post_id, user_id) VALUES (?, ?)
	`, post1.ID.String(), userID.String()).Err()
	if err != nil {
		t.Fatalf("failed to like post: %v", err)
	}

	posts, err := service.ListPostsLikedByUser(userID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(posts) != 1 {
		t.Errorf("expected 1 liked post for user, got %d", len(posts))
	}
	if posts[0].ID != post1.ID {
		t.Errorf("expected liked post ID %s, got %s", post1.ID, posts[0].ID)
	}
}
