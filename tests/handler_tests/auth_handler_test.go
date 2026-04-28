package handlers_test

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"
	"golang.org/x/crypto/bcrypt"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/api/handlers"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils/test_utils"
)

func newAuthHandlerForTest(t *testing.T) (*handlers.AuthHandler, *sql.DB, func()) {
	t.Helper()

	db := testutils.SetupTestDB(t)
	userRepo := repositories.NewUserRepo(db)
	sessionRepo := repositories.NewSessionRepo(db)
	authService := services.NewAuthService(userRepo, sessionRepo)
	handler := handlers.NewAuthHandler(authService, db)

	return handler, db, func() { db.Close() }
}

func TestAuthHandlerRegisterPage(t *testing.T) {
	handler, _, cleanup := newAuthHandlerForTest(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/register", nil)
	rec := httptest.NewRecorder()

	handler.RegisterPage(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "Register") {
		t.Fatalf("expected register page content, got %s", rec.Body.String())
	}
}

func TestAuthHandlerLoginPage(t *testing.T) {
	handler, _, cleanup := newAuthHandlerForTest(t)
	defer cleanup()

	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	rec := httptest.NewRecorder()

	handler.LoginPage(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "Login") {
		t.Fatalf("expected login page content, got %s", rec.Body.String())
	}
}

func TestAuthHandlerRegisterPasswordMismatch(t *testing.T) {
	handler, _, cleanup := newAuthHandlerForTest(t)
	defer cleanup()

	form := url.Values{
		"email":            {"test@example.com"},
		"username":         {"tester"},
		"password":         {"secret123"},
		"confirm_password": {"different"},
	}

	req := httptest.NewRequest(http.MethodPost, "/register/submit", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "Passwords do not match") {
		t.Fatalf("expected password mismatch error, got %s", rec.Body.String())
	}
}

func TestAuthHandlerRegisterSuccessRedirectsAndSetsCookie(t *testing.T) {
	handler, _, cleanup := newAuthHandlerForTest(t)
	defer cleanup()

	form := url.Values{
		"email":            {"test@example.com"},
		"username":         {"tester"},
		"password":         {"secret123"},
		"confirm_password": {"secret123"},
	}

	req := httptest.NewRequest(http.MethodPost, "/register/submit", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	handler.Register(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected status 303, got %d", rec.Code)
	}

	if rec.Header().Get("Location") != "/" {
		t.Fatalf("expected redirect to /, got %s", rec.Header().Get("Location"))
	}

	if len(rec.Result().Cookies()) == 0 {
		t.Fatal("expected session cookie to be set")
	}
}

func TestAuthHandlerLoginSuccessRedirects(t *testing.T) {
	handler, db, cleanup := newAuthHandlerForTest(t)
	defer cleanup()

	hashed, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	user := &models.User{
		ID:        uuid.Must(uuid.NewV4()),
		Email:     "test@example.com",
		UserName:  "tester",
		Role:      "user",
		PassHash:  string(hashed),
		CreatedAt: time.Now(),
	}

	if err := repositories.NewUserRepo(db).CreateUser(user); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	form := url.Values{
		"email":    {"test@example.com"},
		"password": {"secret123"},
	}

	req := httptest.NewRequest(http.MethodPost, "/login/submit", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	handler.Login(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("expected status 303, got %d", rec.Code)
	}

	if rec.Header().Get("Location") != "/" {
		t.Fatalf("expected redirect to /, got %s", rec.Header().Get("Location"))
	}

	if len(rec.Result().Cookies()) == 0 {
		t.Fatal("expected session cookie to be set")
	}
}
