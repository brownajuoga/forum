package handlers

import (
	"database/sql"
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	auth "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
)

type CommentHandler struct {
	service *services.CommentService
	db	  *sql.DB
}

func NewCommentHandler(service *services.CommentService, db *sql.DB) *CommentHandler {
	return &CommentHandler{service: service, db: db}
}

func (h *CommentHandler) CreateCommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Get data from the form
	content := strings.TrimSpace(r.FormValue("content"))
	postIDStr := r.FormValue("post_id")
	parentIDStr := r.FormValue("parent_id")

	// 2. Parse the Post ID (turning text into a UUID)
	postID, err := uuid.FromString(postIDStr)
	if err != nil {
		http.Error(w, "Invalid post ID", http.StatusBadRequest)
		return
	}

	// 3. Get the User ID from the session (Logic depends on your auth system)
	userID, ok := auth.GetUserID(r)
	if !ok || userID == uuid.Nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var parentID *uuid.UUID
	if parentIDStr != "" {
		pid, err := uuid.FromString(parentIDStr)
		if err != nil {
			http.Error(w, "Invalid parent ID", http.StatusBadRequest)
			return
		}
		parentID = &pid
	}

	// 4. Call your Service (The Brain) to save the comment
	err = h.service.AddComment(content, postID, userID, parentID)
	if err != nil {
		http.Error(w, "Failed to create comment", http.StatusInternalServerError)
		return
	}

	// 5. Success! Send the user back to the post page
	http.Redirect(w, r, "/post?id="+postIDStr, http.StatusSeeOther)
}
