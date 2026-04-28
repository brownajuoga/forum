package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gofrs/uuid/v5"
	authmiddleware "learn.zone01kisumu.ke/git/aabrown/forum/internal/api/middleware"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
)

type ReactionHandler struct {
	service *services.ReactionService
}

func NewReactionHandler(service *services.ReactionService) *ReactionHandler {
	return &ReactionHandler{service: service}
}

func (h *ReactionHandler) SetPostReaction(w http.ResponseWriter, r *http.Request) {
	ajax := r.Header.Get("X-Requested-With") == "XMLHttpRequest"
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

	userID, ok := authmiddleware.GetUserID(r)
	if !ok || userID == uuid.Nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	reaction := models.ReactionType(strings.TrimSpace(r.FormValue("reaction_type")))
	if reaction != models.Like && reaction != models.Dislike {
		http.Error(w, "Invalid reaction", http.StatusBadRequest)
		return
	}

	if err := h.service.SetPostReaction(userID, postID, reaction); err != nil {
		http.Error(w, "Failed to save reaction", http.StatusInternalServerError)
		return
	}

	if ajax {
		likes, dislikes, err := h.service.GetPostReactionCounts(postID)
		if err != nil {
			http.Error(w, "Failed to fetch counts", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"likes":    likes,
			"dislikes": dislikes,
		})
		return
	}

	http.Redirect(w, r, "/post?id="+postID.String(), http.StatusSeeOther)
}

func (h *ReactionHandler) SetCommentReaction(w http.ResponseWriter, r *http.Request) {
	ajax := r.Header.Get("X-Requested-With") == "XMLHttpRequest"
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	commentID, err := uuid.FromString(strings.TrimSpace(r.FormValue("comment_id")))
	if err != nil {
		http.Error(w, "Invalid comment ID", http.StatusBadRequest)
		return
	}

	postID := strings.TrimSpace(r.FormValue("post_id"))
	userID, ok := authmiddleware.GetUserID(r)
	if !ok || userID == uuid.Nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	reaction := models.ReactionType(strings.TrimSpace(r.FormValue("reaction_type")))
	if reaction != models.Like && reaction != models.Dislike {
		http.Error(w, "Invalid reaction", http.StatusBadRequest)
		return
	}

	if err := h.service.SetCommentReaction(userID, commentID, reaction); err != nil {
		http.Error(w, "Failed to save reaction", http.StatusInternalServerError)
		return
	}

	if ajax {
		likes, dislikes, err := h.service.GetCommentReactionCounts(commentID)
		if err != nil {
			http.Error(w, "Failed to fetch counts", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"likes":    likes,
			"dislikes": dislikes,
		})
		return
	}

	http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
}
