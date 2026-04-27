package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
	"strings"
	"path/filepath"

	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/auth"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils"

)

type AuthHandler struct {
	authService *services.AuthService
	db          *sql.DB
}

func NewAuthHandler(authService *services.AuthService, db *sql.DB) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		db:          db,
	}
}

// serves the registration form
func (h *AuthHandler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	root, _ := utils.FindModuleRoot()
	path := filepath.Join(root, "web", "templates", "register.html")
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, BuildViewData(h.db, r, nil))
}

// handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")
	confirmPassword := r.FormValue("confirm_password")

	// Validation
	if email == "" || username == "" || password == "" {
		h.renderRegisterError(w, "All fields are required")
		return
	}

	if password != confirmPassword {
		h.renderRegisterError(w, "Passwords do not match")
		return
	}

	if len(password) < 6 {
		h.renderRegisterError(w, "Password must be at least 6 characters")
		return
	}

	// Register user
	user, err := h.authService.Register(email, username, password)
	if err != nil {
		h.renderRegisterError(w, err.Error())
		return
	}

	if err := auth.Create(h.db, w, user.ID); err != nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// serves the login form
func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	root, _ := utils.FindModuleRoot()
	path := filepath.Join(root, "web", "templates", "login.html")
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}
	tmpl.Execute(w, BuildViewData(h.db, r, nil))
}

// handles user login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseForm()
	if err != nil {
		http.Error(w, "Invalid form", http.StatusBadRequest)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if email == "" || password == "" {
		h.renderLoginError(w, "Email and password are required")
		return
	}

	user, err := h.authService.Login(email, password)
	if err != nil {
		h.renderLoginError(w, err.Error())
		return
	}

	if err := auth.Create(h.db, w, user.ID); err != nil {
		h.renderLoginError(w, "Failed to create session")
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	auth.Destroy(h.db, w, r)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Helper: render registration error
func (h *AuthHandler) renderRegisterError(w http.ResponseWriter, errorMsg string) {
	root, _ := utils.FindModuleRoot()
	path := filepath.Join(root, "web", "templates", "register.html")
	tmpl, _ := template.ParseFiles(path)
	data := map[string]interface{}{
		"Error": errorMsg,
	}
	tmpl.Execute(w, BuildViewData(h.db, nil, data))
}

// Helper: render login error
func (h *AuthHandler) renderLoginError(w http.ResponseWriter, errorMsg string) {
	root, _ := utils.FindModuleRoot()
	path := filepath.Join(root, "web", "templates", "login.html")
	tmpl, _ := template.ParseFiles(path)
	data := map[string]interface{}{
		"Error": errorMsg,
	}
	tmpl.Execute(w, BuildViewData(h.db, nil, data))
}

func (h *AuthHandler) GetCurrentUserID(r *http.Request) (uuid.UUID, error) {
	token, err := auth.GetCookieValue(r)
	if err != nil {
		return uuid.Nil, err
	}

	userID, err := auth.Validate(h.db, token)
	if err != nil {
		return uuid.Nil, err
	}
	return uuid.FromString(userID)
}
