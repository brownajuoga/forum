package handlers

import (
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils"
)

type CommentHandler struct {
	commentService *services.CommentService
	postService    *services.PostService
}

func NewCommentHandler(
	commentService *services.CommentService,
	postService *services.PostService,
) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
		postService:    postService,
	}
}

func (h *CommentHandler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.ErrorViewer(w, r, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if err := r.ParseForm(); err != nil {
		utils.ErrorViewer(w, r, http.StatusBadRequest, "Invalid form")
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	postIDStr := strings.TrimSpace(r.FormValue("post_id"))
	if content == "" {
		http.Redirect(w, r, "/post?id="+postIDStr, http.StatusSeeOther)
		return
	}

	postID, err := uuid.FromString(postIDStr)
	if err != nil {
		utils.ErrorViewer(w, r, http.StatusNotFound, "Invalid post ID")
		return
	}

	userID, ok := middleware.GetUserID(r)
	if !ok || userID == uuid.Nil {
		utils.ErrorViewer(w, r, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var parentID *uuid.UUID
	err = h.commentService.AddComment(content, postID, userID, parentID)
	if err != nil {
		utils.ErrorViewer(w, r, http.StatusInternalServerError, "Failed to create comment")
		return
	}

	http.Redirect(w, r, "/post?id="+postIDStr, http.StatusSeeOther)
}

// CreateReplyHandler handles replies to existing comments
func (h *CommentHandler) CreateReplyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.ErrorViewer(w, r, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	if err := r.ParseForm(); err != nil {
		utils.ErrorViewer(w, r, http.StatusBadRequest, "Invalid form")
		return
	}

	// Extract parentID from form value
	parentIDStr := strings.TrimSpace(r.FormValue("parentID"))
	parentID, err := uuid.FromString(parentIDStr)
	if err != nil {
		utils.ErrorViewer(w, r, http.StatusBadRequest, "Invalid parent comment ID")
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" {
		http.Redirect(w, r, "/post?id="+r.FormValue("post_id"), http.StatusSeeOther)
		return
	}

	postIDStr := strings.TrimSpace(r.FormValue("post_id"))
	postID, err := uuid.FromString(postIDStr)
	if err != nil {
		utils.ErrorViewer(w, r, http.StatusBadRequest, "Invalid post ID")
		return
	}

	userID, ok := middleware.GetUserID(r)
	if !ok || userID == uuid.Nil {
		utils.ErrorViewer(w, r, http.StatusUnauthorized, "Unauthorized")
		return
	}

	// Call service to add reply with parentID
	err = h.commentService.AddComment(content, postID, userID, &parentID)
	if err != nil {
		utils.ErrorViewer(w, r, http.StatusInternalServerError, "Failed to create reply")
		return
	}

	http.Redirect(w, r, "/post?id="+postIDStr, http.StatusSeeOther)
}

func (h *CommentHandler) DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	commentIDStr := r.FormValue("comment_id")
	commentID, err := uuid.FromString(commentIDStr)
	if err != nil {
		http.Error(w, "Invalid comment ID", http.StatusBadRequest)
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

	// Get the post author ID to check if the requesting user is the post author
	post, err := h.postService.GetPostByID(postID)
	if err != nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	if err := h.commentService.DeleteComment(commentID, requestingUserID, post.UserID); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	http.Redirect(w, r, "/post?id="+postID.String(), http.StatusSeeOther)
}
