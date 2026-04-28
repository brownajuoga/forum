package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofrs/uuid/v5"
	handler "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/handlers"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils/test_utils"
)

func TestCreatePostHandler(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	post_repo := repositories.NewPostRepo(db)
	comment_repo := repositories.NewCommentRepository(db)
	reaction_repo := repositories.NewReactionRepository(db)
	post_service := services.NewPostService(post_repo)
	comment_service := services.NewCommentService(comment_repo) 
	reaction_service := services.NewReactionService(reaction_repo)
	handler := handler.NewPostHandler(db, post_service, comment_service, reaction_service)

	post := models.Post{
		ID:       uuid.Must(uuid.NewV4()),
		UserID:   uuid.Must(uuid.NewV4()),
		Title:    "Test Post",
		Content:  "This is a test post.",
		Categories: []models.Category{{ID: uuid.Must(uuid.NewV4())}},
	}

	postData := map[string]interface{}{
		"user_id":   post.UserID.String(),
		"title":     post.Title,
		"content":   post.Content,
		"categories": []string{post.Categories[0].ID.String()},
	}
	postJSON, _ := json.Marshal(postData)

	req, err := http.NewRequest("POST", "/posts", bytes.NewBuffer(postJSON))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler.CreatePost(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestGetPostByIDHandler(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	post_repo := repositories.NewPostRepo(db)
	comment_repo := repositories.NewCommentRepository(db)
	reaction_repo := repositories.NewReactionRepository(db)
	post_service := services.NewPostService(post_repo)
	comment_service := services.NewCommentService(comment_repo) 
	reaction_service := services.NewReactionService(reaction_repo)
	handler := handler.NewPostHandler(db, post_service, comment_service, reaction_service)

	post := testutils.NewTestPost()
	_ = post_service.CreatePost(&post)

	req, err := http.NewRequest("GET", "/posts/"+post.ID.String(), nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.GetPostByID(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestListAllPostsHandler(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	post_repo := repositories.NewPostRepo(db)
	comment_repo := repositories.NewCommentRepository(db)
	reaction_repo := repositories.NewReactionRepository(db)
	post_service := services.NewPostService(post_repo)
	comment_service := services.NewCommentService(comment_repo) 
	reaction_service := services.NewReactionService(reaction_repo)
	handler := handler.NewPostHandler(db, post_service, comment_service, reaction_service)

	post1 := testutils.NewTestPost()
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"
	_ = post_service.CreatePost(&post1)
	_ = post_service.CreatePost(&post2)

	req, err := http.NewRequest("GET", "/posts", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.ListAllPosts(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestlistPostsByUserHandler(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	post_repo := repositories.NewPostRepo(db)
	comment_repo := repositories.NewCommentRepository(db)
	reaction_repo := repositories.NewReactionRepository(db)
	post_service := services.NewPostService(post_repo)
	comment_service := services.NewCommentService(comment_repo) 
	reaction_service := services.NewReactionService(reaction_repo)
	handler := handler.NewPostHandler(db, post_service, comment_service, reaction_service)

	userID := uuid.Must(uuid.NewV4())
	post1 := testutils.NewTestPost()
	post1.UserID = userID
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"
	post2.UserID = userID

	_ = post_service.CreatePost(&post1)
	_ = post_service.CreatePost(&post2)

	req, err := http.NewRequest("GET", "/posts?user_id="+userID.String(), nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.ListPostsByUser(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestListPostsByCategoryHandler(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	post_repo := repositories.NewPostRepo(db)
	comment_repo := repositories.NewCommentRepository(db)
	reaction_repo := repositories.NewReactionRepository(db)
	post_service := services.NewPostService(post_repo)
	comment_service := services.NewCommentService(comment_repo) 
	reaction_service := services.NewReactionService(reaction_repo)
	handler := handler.NewPostHandler(db, post_service, comment_service, reaction_service)

	categoryID := uuid.Must(uuid.NewV4())
	post1 := testutils.NewTestPost()
	post1.Categories = []models.Category{{ID: categoryID}}
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"
	post2.Categories = []models.Category{{ID: categoryID}}

	_ = post_service.CreatePost(&post1)
	_ = post_service.CreatePost(&post2)

	req, err := http.NewRequest("GET", "/posts?category_id="+categoryID.String(), nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.ListPostsByCategory(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}

func TestListPostsLikedByUserHandler(t *testing.T) {
	db := testutils.SetupTestDB(t)
	defer db.Close()

	post_repo := repositories.NewPostRepo(db)
	comment_repo := repositories.NewCommentRepository(db)
	reaction_repo := repositories.NewReactionRepository(db)
	post_service := services.NewPostService(post_repo)
	comment_service := services.NewCommentService(comment_repo) 
	reaction_service := services.NewReactionService(reaction_repo)
	handler := handler.NewPostHandler(db, post_service, comment_service, reaction_service)

	userID := uuid.Must(uuid.NewV4())
	post1 := testutils.NewTestPost()
	post2 := testutils.NewTestPost()
	post2.ID = uuid.Must(uuid.NewV4())
	post2.Title = "Second Post"

	_ = post_service.CreatePost(&post1)
	_ = post_service.CreatePost(&post2)

	req, err := http.NewRequest("GET", "/posts?liked_by="+userID.String(), nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.ListLikedPosts(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}
}