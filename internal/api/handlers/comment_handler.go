package handlers

import (
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	authmiddleware "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
)

type CommentHandler struct {
	service *services.CommentService
}

func NewCommentHandler(service *services.CommentService) *CommentHandler {
	return &CommentHandler{service: service}
}

func (h *CommentHandler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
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
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	userID, ok := authmiddleware.GetUserID(r)
	if !ok || userID == uuid.Nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	err = h.service.AddComment(content, postID, userID, nil)
	if err != nil {
		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post?id="+postIDStr, http.StatusSeeOther)
}
