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

<<<<<<< HEAD
func (h *PostHandler) GetPostByIDHandler(w http.ResponseWriter, r *http.Request) {
    idStr := r.PathValue("id")

    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "invalid post id", http.StatusBadRequest)
        return
    }

    post, err := h.service.GetPostByID(id)
    if err != nil {
        http.Error(w, err.Error(), http.StatusNotFound)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(post)
}
<<<<<<< HEAD

func (h *PostHandler) GetAllPostsHandler(w http.ResponseWriter, r *http.Request) {
    posts, err := h.service.GetAllPosts()
    if err != nil {
        http.Error(w, "failed to fetch posts", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(posts)
<<<<<<< HEAD
}

func (h *PostHandler) UpdatePostHandler(w http.ResponseWriter, r *http.Request) {
    idStr := r.PathValue("id")

    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "invalid post id", http.StatusBadRequest)
        return
    }

    var post models.Post

    err = json.NewDecoder(r.Body).Decode(&post)
    if err != nil {
        http.Error(w, "invalid request body", http.StatusBadRequest)
        return
    }

    post.ID = id

    err = h.service.UpdatePost(&post)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(post)
}

func (h *PostHandler) DeletePostHandler(w http.ResponseWriter, r *http.Request) {
    idStr := r.PathValue("id")

    id, err := strconv.Atoi(idStr)
    if err != nil {
        http.Error(w, "invalid post id", http.StatusBadRequest)
        return
    }

    err = h.service.DeletePost(id)
    if err != nil {
        http.Error(w, err.Error(), http.StatusNotFound)
        return
    }

    w.WriteHeader(http.StatusNoContent)
=======
>>>>>>> f387655 (feat(handler): implemented GetAllPostsHandler to return all records as JSON)
}
=======
>>>>>>> eabb1f9 (feat(handler): implemented GetPostByIDHandler to retrieve posts by URL parameter)
=======
>>>>>>> c4c6a00 (feat(handler): implemented CreatePostHandler to process post creation requests)
