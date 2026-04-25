package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/gofrs/uuid/v5"

	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
)

// ReactionHandler handles HTTP requests for reactions.
type ReactionHandler struct {
	ReactionService *services.ReactionService
}

// NewReactionHandler creates a new ReactionHandler with the given ReactionService.
func NewReactionHandler(reactionService *services.ReactionService) *ReactionHandler {
	return &ReactionHandler{ReactionService: reactionService}
}

// SetPostReaction handles toggling a reaction on a post.
// Expected JSON body: { "userID": "uuid", "postID": "uuid", "reaction_type": "like"|"dislike" }
func (h *ReactionHandler) SetPostReaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		UserID       string              `json:"userID"`
		PostID       string              `json:"postID"`
		ReactionType models.ReactionType `json:"reaction_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	userID, err := uuid.FromString(req.UserID)
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}
	postID, err := uuid.FromString(req.PostID)
	if err != nil {
		http.Error(w, "invalid post ID", http.StatusBadRequest)
		return
	}

	if err := h.ReactionService.SetPostReaction(userID, postID, req.ReactionType); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// SetCommentReaction handles toggling a reaction on a comment.
// Expected JSON body: { "userID": "uuid", "commentID": "uuid", "reaction_type": "like"|"dislike" }
func (h *ReactionHandler) SetCommentReaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		UserID       string              `json:"userID"`
		CommentID    string              `json:"commentID"`
		ReactionType models.ReactionType `json:"reaction_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	userID, err := uuid.FromString(req.UserID)
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}
	commentID, err := uuid.FromString(req.CommentID)
	if err != nil {
		http.Error(w, "invalid comment ID", http.StatusBadRequest)
		return
	}

	if err := h.ReactionService.SetCommentReaction(userID, commentID, req.ReactionType); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}
