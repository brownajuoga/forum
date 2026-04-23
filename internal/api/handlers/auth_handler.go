package handlers

import (
    "html/template"
    "net/http"
    "strings"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
    "github.com/gofrs/uuid/v5"
)

type AuthHandler struct {
    authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
    return &AuthHandler{
        authService: authService,
    }
}

// serves the registration form
func (h *AuthHandler) RegisterPage(w http.ResponseWriter, r *http.Request) {
    tmpl, err := template.ParseFiles("web/templates/register.html")
    if err != nil {
        http.Error(w, "Template error", http.StatusInternalServerError)
        return
    }
    tmpl.Execute(w, nil)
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

    // Register user (removed unused variable)
    _, err = h.authService.Register(email, username, password)
    if err != nil {
        h.renderRegisterError(w, err.Error())
        return
    }

    // Auto-login after registration
    _, session, err := h.authService.Login(email, password)
    if err != nil {
        // Registration succeeded but login failed - redirect to login page
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

    // Set session cookie
    http.SetCookie(w, &http.Cookie{
        Name:     "session_id",
        Value:    session.ID.String(),
        Expires:  session.ExpiresAt,
        HttpOnly: true,
        Path:     "/",
    })

    http.Redirect(w, r, "/", http.StatusSeeOther)
}

// serves the login form
func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
    tmpl, err := template.ParseFiles("web/templates/login.html")
    if err != nil {
        http.Error(w, "Template error", http.StatusInternalServerError)
        return
    }
    tmpl.Execute(w, nil)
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

    // Removed unused variable 'user'
    _, session, err := h.authService.Login(email, password)
    if err != nil {
        h.renderLoginError(w, err.Error())
        return
    }

    // Set session cookie
    http.SetCookie(w, &http.Cookie{
        Name:     "session_id",
        Value:    session.ID.String(),
        Expires:  session.ExpiresAt,
        HttpOnly: true,
        Path:     "/",
    })

    // Redirect to homepage
    http.Redirect(w, r, "/", http.StatusSeeOther)
}

// user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
    // Get session cookie
    cookie, err := r.Cookie("session_id")
    if err == nil {
        sessionID, parseErr := uuid.FromString(cookie.Value)
        if parseErr == nil {
            h.authService.Logout(sessionID)
        }
    }

    // Clear cookie
    http.SetCookie(w, &http.Cookie{
        Name:     "session_id",
        Value:    "",
        MaxAge:   -1,
        HttpOnly: true,
        Path:     "/",
    })

    http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Helper: render registration error
func (h *AuthHandler) renderRegisterError(w http.ResponseWriter, errorMsg string) {
    tmpl, _ := template.ParseFiles("web/templates/register.html")
    data := map[string]interface{}{
        "Error": errorMsg,
    }
    tmpl.Execute(w, data)
}

// Helper: render login error
func (h *AuthHandler) renderLoginError(w http.ResponseWriter, errorMsg string) {
    tmpl, _ := template.ParseFiles("web/templates/login.html")
    data := map[string]interface{}{
        "Error": errorMsg,
    }
    tmpl.Execute(w, data)
}