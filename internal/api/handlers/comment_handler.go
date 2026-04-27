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
	service *services.CommentService
}

func NewCommentHandler(service *services.CommentService) *CommentHandler {
	return &CommentHandler{service: service}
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

	err = h.service.AddComment(content, postID, userID, nil)
	if err != nil {
		utils.ErrorViewer(w, r, http.StatusInternalServerError, "Failed to create comment")
		return
	}

	http.Redirect(w, r, "/post?id="+postIDStr, http.StatusSeeOther)
}
