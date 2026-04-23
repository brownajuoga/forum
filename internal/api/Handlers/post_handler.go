package handler

type PostHandler struct {
    service interfaces.PostServiceInterface
}

func NewPostHandler(service interfaces.PostServiceInterface) *PostHandler {
    return &PostHandler{service: service}
}

func (h *PostHandler) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
    var post models.Post

    err := json.NewDecoder(r.Body).Decode(&post)
    if err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }

    err = h.service.CreatePost(&post)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(post)
}

