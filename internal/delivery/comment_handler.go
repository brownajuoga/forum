package delivery

import (
    "net/http"
)

// DeleteCommentHandler listens for the delete request from the UI
func (h *CommentHandler) DeleteCommentHandler(w http.ResponseWriter, r *http.Request) {
    // 1. Safety check: only allow POST to prevent accidental deletions
    if r.Method != http.MethodPost {
        http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        return
    }

    // 2. Extract the IDs
    commentID := r.FormValue("comment_id")
    userID := h.sessionProvider.GetUserID(r) // Gets the logged-in user's ID

    // 3. Ask the Service to handle the deletion logic
    err := h.service.DeleteComment(commentID, userID)
    if err != nil {
        http.Error(w, "Unauthorized or Comment not found", http.StatusUnauthorized)
        return
    }

    // 4. Success! Send the user back to the post they were viewing
    http.Redirect(w, r, r.Header.Get("Referer"), http.StatusSeeOther)
}
