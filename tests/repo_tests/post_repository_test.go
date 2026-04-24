package repositories_test

import (
<<<<<<< HEAD
	// "database/sql"
=======
	"database/sql"
>>>>>>> 6e53b37 (test(repository): add unit tests for post repository CRUD operations)
	"testing"

	"github.com/gofrs/uuid/v5"
	_ "github.com/mattn/go-sqlite3"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils/test_utils"
)

func TestCreatePost(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	post := testutils.NewTestPost()

<<<<<<< HEAD
	err := repo.CreatePost(&post)
=======
	err := repo.CreatePost(post)
>>>>>>> 6e53b37 (test(repository): add unit tests for post repository CRUD operations)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

func TestGetPostByID(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	post := testutils.NewTestPost()
<<<<<<< HEAD
	_ = repo.CreatePost(&post)
=======
	_ = repo.CreatePost(post)
>>>>>>> 6e53b37 (test(repository): add unit tests for post repository CRUD operations)

	found, err := repo.GetPostByID(post.ID)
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
	post1 := testutils.NewTestPost()
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"
<<<<<<< HEAD
	_ = repo.CreatePost(&post1)
	_ = repo.CreatePost(&post2)
=======
	_ = repo.CreatePost(post1)
	_ = repo.CreatePost(post2)
>>>>>>> 6e53b37 (test(repository): add unit tests for post repository CRUD operations)

	posts, err := repo.ListAllPosts()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(posts) != 2 {
		t.Errorf("expected 2 posts, got %d", len(posts))
	}
}

func TestListPostsByUser(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	post1 := testutils.NewTestPost()
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.UserID = post1.UserID
	post2.Title = "Second Post"
<<<<<<< HEAD
	_ = repo.CreatePost(&post1)
	_ = repo.CreatePost(&post2)
=======
	_ = repo.CreatePost(post1)
	_ = repo.CreatePost(post2)
>>>>>>> 6e53b37 (test(repository): add unit tests for post repository CRUD operations)

	posts, err := repo.ListPostsByUser(post1.UserID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(posts) != 2 {
		t.Errorf("expected 2 posts for user, got %d", len(posts))
	}
}

func TestListPostsByCategory(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	post1 := testutils.NewTestPost()
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"
<<<<<<< HEAD
	_ = repo.CreatePost(&post1)
	_ = repo.CreatePost(&post2)
=======
	_ = repo.CreatePost(post1)
	_ = repo.CreatePost(post2)
>>>>>>> 6e53b37 (test(repository): add unit tests for post repository CRUD operations)

	// Associate post1 with a category
	categoryID := uuid.Must(uuid.NewV4())
	_, err := db.Exec(`
		INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)
	`, post1.ID, categoryID)
	if err != nil {
		t.Fatalf("failed to associate post with category: %v", err)
	}

	posts, err := repo.ListPostsByCategory(categoryID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(posts) != 1 {
		t.Errorf("expected 1 post for category, got %d", len(posts))
	}
	if posts[0].ID != post1.ID {
		t.Errorf("expected post ID %s, got %s", post1.ID, posts[0].ID)
	}
}

func TestListPostsLikedByUser(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	repo := repositories.NewPostRepo(db)
	post1 := testutils.NewTestPost()
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"
<<<<<<< HEAD
	_ = repo.CreatePost(&post1)
	_ = repo.CreatePost(&post2)
=======
	_ = repo.CreatePost(post1)
	_ = repo.CreatePost(post2)
>>>>>>> 6e53b37 (test(repository): add unit tests for post repository CRUD operations)

	// User likes post1
	_, err := db.Exec(`
		INSERT INTO post_reactions (post_id, user_id, reaction_type) VALUES (?, ?, ?)
	`, post1.ID, post1.UserID, "like")
	if err != nil {
		t.Fatalf("failed to add reaction: %v", err)
	}

	posts, err := repo.ListPostsLikedByUser(post1.UserID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(posts) != 1 {
		t.Errorf("expected 1 liked post, got %d", len(posts))
	}
	if posts[0].ID != post1.ID {
		t.Errorf("expected liked post ID %s, got %s", post1.ID, posts[0].ID)
	}
}
