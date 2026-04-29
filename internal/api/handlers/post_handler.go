package handlers

import (
	"database/sql"
	"log"
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils"
)

type PostHandler struct {
	db              *sql.DB
	service         *services.PostService
	commentService  *services.CommentService
	reactionService *services.ReactionService
}

func NewPostHandler(db *sql.DB, service *services.PostService, commentService *services.CommentService, reactionService *services.ReactionService) *PostHandler {
	return &PostHandler{db: db, service: service, commentService: commentService, reactionService: reactionService}
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	categoryStrs := r.Form["categories"]

	userID, ok := middleware.GetUserID(r)
	if !ok || userID == uuid.Nil {
		h.renderCreatePostError(w, r, "Unable to identify the logged-in user")
		return
	}

	post := &models.Post{
		ID:      uuid.Must(uuid.NewV4()),
		UserID:  userID,
		Title:   title,
		Content: content,
	}

	for _, cat := range categoryStrs {
		catID, err := uuid.FromString(cat)
		if err != nil {
			h.renderCreatePostError(w, r, "Invalid category ID: "+cat)
			return
		}
		post.Categories = append(post.Categories, models.Category{ID: catID})
	}

	if err := h.service.CreatePost(post); err != nil {
		h.renderCreatePostError(w, r, err.Error())
		return
	}

	http.Redirect(w, r, "/posts", http.StatusSeeOther)
}

func (h *PostHandler) GetPostCreateForm(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/post/new" {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		var user *models.User
		currentUserID, hasCurrentUser := middleware.GetUserID(r)

		if hasCurrentUser && currentUserID != uuid.Nil {
			userRepo := repositories.NewUserRepo(h.db)
			user, _ = userRepo.GetUserByID(currentUserID)
		}

			utils.TemplateExecuter(w, r, "create_post", BuildViewData(h.db, r, map[string]interface{}{
				"CurrentUserID":  currentUserID,
				"HasCurrentUser": hasCurrentUser,
				"IsAuthenticated": hasCurrentUser,
				"Username":       user.UserName,
			}))
		case http.MethodPost:
			h.CreatePost(w, r)
		default:
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		}
}

func (h *PostHandler) GetPostByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	id, err := uuid.FromString(idStr)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	post, err := h.service.GetPostByID(id)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	comments, err := h.commentService.GetCommentsForPost(id)
	if err != nil {
		http.Error(w, "Failed to fetch comments", http.StatusInternalServerError)
		return
	}

	// Build nested comment tree up to depth 4 and count total comments
	var buildTree func(c *models.Comment, currentDepth int) int
	buildTree = func(c *models.Comment, currentDepth int) int {
		// Set depth level for this comment (0 for top-level)
		c.Depth = currentDepth - 1

		// Stop recursing beyond allowed depth (max currentDepth = 5 => max Depth = 4)
		if currentDepth >= 5 {
			return 0
		}

		total := 0
		replies, err := h.commentService.GetReplies(c.ID)
		if err != nil {
			return 0
		}
		for _, r := range replies {
			likes, dislikes, err := h.reactionService.GetCommentReactionCounts(r.ID)
			if err == nil {
				r.LikeCount = likes
				r.DislikeCount = dislikes
			}
			childCount := buildTree(r, currentDepth+1) // populate r.Replies and set r.Depth
			c.Replies = append(c.Replies, r)
			total++             // count this reply
			total += childCount // add count of nested replies
		}
		return total
	}

	totalCommentCount := 0
	for _, comment := range comments {
		likes, dislikes, err := h.reactionService.GetCommentReactionCounts(comment.ID)
		if err != nil {
			http.Error(w, "Failed to fetch comment reactions", http.StatusInternalServerError)
			return
		}
		comment.LikeCount = likes
		comment.DislikeCount = dislikes
		totalCommentCount++                        // count this top-level comment
		totalCommentCount += buildTree(comment, 1) // count all nested replies
	}

	// Determine authentication status
	data := map[string]interface{}{
		"Post":         post,
		"Comments":     comments,
		"CommentCount": totalCommentCount,
	}
	BuildViewData(h.db, r, data)
	isAuth := data["IsAuthenticated"].(bool)

	// Set IsAuthenticated on all comments (including nested replies)
	var setAuth func(c *models.Comment)
	setAuth = func(c *models.Comment) {
		c.IsAuthenticated = isAuth
		for _, reply := range c.Replies {
			setAuth(reply)
		}
	}
	for _, comment := range comments {
		setAuth(comment)
	}

	if err := utils.TemplateExecuter(w, r, "post", data); err != nil {
		log.Printf("post template execute error %v", err)
	}
}

func (h *PostHandler) ListAllPosts(w http.ResponseWriter, r *http.Request) {
	posts, err := h.service.ListAllPosts()
	if err != nil {
		http.Error(w, "Failed to fetch posts", http.StatusInternalServerError)
		return
	}

	if err := utils.TemplateExecuter(w, r, "index", BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
}

func (h *PostHandler) ListPostsByUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("user_id")
	userID, err := uuid.FromString(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	posts, err := h.service.ListPostsByUser(userID)
	if err != nil {
		http.Error(w, "Error fetching posts", http.StatusInternalServerError)
		return
	}

	if err := utils.TemplateExecuter(w, r, "index", BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
}

func (h *PostHandler) ListPostsByCategory(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("category_id")
	categoryID, err := uuid.FromString(idStr)
	if err != nil {
		http.Error(w, "Invalid category ID", http.StatusBadRequest)
		return
	}

	posts, err := h.service.ListPostsByCategory(categoryID)
	if err != nil {
		http.Error(w, "Error fetching posts", http.StatusInternalServerError)
		return
	}

	if err := utils.TemplateExecuter(w, r, "index", BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
}

func (h *PostHandler) ListLikedPosts(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("user_id")
	userID, err := uuid.FromString(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	posts, err := h.service.ListPostsLikedByUser(userID)
	if err != nil {
		http.Error(w, "Error fetching posts", http.StatusInternalServerError)
		return
	}

	if err := utils.TemplateExecuter(w, r, "index", BuildViewData(h.db, r, map[string]interface{}{
		"Posts": posts,
	})); err != nil {
		log.Printf("posts template execute error: %v", err)
	}
}

// Helper: render create post page with an error
func (h *PostHandler) renderCreatePostError(w http.ResponseWriter, r *http.Request, errorMsg string) {
	currentUserID, hasCurrentUser := middleware.GetUserID(r)
	if err := utils.TemplateExecuter(w, r, "create_post", BuildViewData(h.db, r, map[string]interface{}{
		"Error":          errorMsg,
		"CurrentUserID":  currentUserID,
		"HasCurrentUser": hasCurrentUser,
	})); err != nil {
		log.Printf("create_post template execute error: %v", err)
	}
}

// GetEditPostForm serves the edit post form on GET and processes the form submission on POST
func (h *PostHandler) GetEditPostForm(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        idStr := r.URL.Query().Get("id")
        postID, err := uuid.FromString(idStr)
        if err != nil {
            http.Error(w, "Invalid post ID", http.StatusBadRequest)
            return
        }

		post, err := h.service.GetPostByID(postID)
        if err != nil {
            http.Error(w, "Post not found", http.StatusNotFound)
            return
        }

		// Only the author of the post should be allowed to access the edit form
		currentUserID, ok := middleware.GetUserID(r)
        if !ok || currentUserID != post.UserID {
            http.Error(w, "You are not allowed to edit this post", http.StatusForbidden)
            return
        }

        if err := utils.TemplateExecuter(w, r, "edit_post", BuildViewData(h.db, r, map[string]interface{}{
            "Post": post,
        })); err != nil {
            log.Printf("edit_post template execute error: %v", err)
        }

	case http.MethodPost:
        h.EditPost(w, r)

    default:
        http.Redirect(w, r, "/login", http.StatusSeeOther)
    }
}

// EditPost processes the edit post form submission. It validates the input and updates the post if valid.
func (h *PostHandler) EditPost(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        http.Error(w, "Invalid form", http.StatusBadRequest)
        return
    }

    idStr := r.FormValue("post_id")
    postID, err := uuid.FromString(idStr)
    if err != nil {
        http.Error(w, "Invalid post ID", http.StatusBadRequest)
        return
    }

	currentUserID, ok := middleware.GetUserID(r)
    if !ok || currentUserID == uuid.Nil {
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

    title := strings.TrimSpace(r.FormValue("title"))
    content := strings.TrimSpace(r.FormValue("content"))

    post := &models.Post{
        ID:      postID,
        UserID:  currentUserID, // Ensure the user ID is set to the current user to enforce ownership
        Title:   title,
        Content: content,
    }

	if err := h.service.UpdatePost(post); err != nil {
		
        // Re-render the edit form with the error message and preserve the user's input
        existingPost, _ := h.service.GetPostByID(postID)
        if existingPost != nil {
            existingPost.Title = title     // preserve what the user typed
            existingPost.Content = content
        }
        if err2 := utils.TemplateExecuter(w, r, "edit_post", BuildViewData(h.db, r, map[string]interface{}{
            "Post":  existingPost,
            "Error": err.Error(),
        })); err2 != nil {
            log.Printf("edit_post template execute error: %v", err2)
        }
        return
    }

    // On successful update, redirect back to the post page
    http.Redirect(w, r, "/post?id="+postID.String(), http.StatusSeeOther)
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	postIDStr := r.FormValue("post_id")
	postID, err := uuid.FromString(postIDStr)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	requestingUserID, ok := middleware.GetUserID(r)
	if !ok || requestingUserID == uuid.Nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.service.DeletePost(postID, requestingUserID); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	http.Redirect(w, r, "/posts", http.StatusSeeOther)
}