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

	var parentID *uuid.UUID
	parentIDStr := strings.TrimSpace(r.FormValue("parent_id"))
	if parentIDStr != "" {
		pid, err := uuid.FromString(parentIDStr)
		if err != nil {
			http.Error(w, "Invalid parent comment ID", http.StatusBadRequest)
			return
		}
		parentID = &pid
	}

	err = h.service.AddComment(content, postID, userID, parentID)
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
	err = h.service.AddComment(content, postID, userID, &parentID)
	if err != nil {
		utils.ErrorViewer(w, r, http.StatusInternalServerError, "Failed to create reply")
		return
	}

	http.Redirect(w, r, "/post?id="+postIDStr, http.StatusSeeOther)
}
