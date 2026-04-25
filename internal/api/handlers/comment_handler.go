package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	authmiddleware "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
)

type CommentHandler struct {
	service *services.CommentService
	db      *sql.DB
}

func NewCommentHandler(service *services.CommentService, db *sql.DB) *CommentHandler {
	return &CommentHandler{service: service, db: db}
}

func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	postID, err := uuid.FromString(strings.TrimSpace(r.FormValue("post_id")))
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	content := strings.TrimSpace(r.FormValue("content"))
	if content == "" {
		http.Redirect(w, r, "/post?id="+postID.String(), http.StatusSeeOther)
		return
	}

	userID, ok := authmiddleware.GetUserID(r)
	if !ok || userID == uuid.Nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.service.AddComment(content, postID, userID, nil); err != nil {
		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post?id="+postID.String(), http.StatusSeeOther)
}
