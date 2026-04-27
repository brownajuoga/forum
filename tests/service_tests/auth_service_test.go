package services_test

import (
	"errors"
	"testing"
	"time"

	"github.com/gofrs/uuid/v5"
	"golang.org/x/crypto/bcrypt"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/services"
)

type fakeUserRepo struct {
	createErr error
	byEmail   map[string]*models.User
	byID      map[uuid.UUID]*models.User
	created   *models.User
}

func (f *fakeUserRepo) CreateUser(user *models.User) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.created = user
	if f.byEmail == nil {
		f.byEmail = map[string]*models.User{}
	}
	if f.byID == nil {
		f.byID = map[uuid.UUID]*models.User{}
	}
	f.byEmail[user.Email] = user
	f.byID[user.ID] = user
	return nil
}

func (f *fakeUserRepo) GetUserByEmail(email string) (*models.User, error) {
	if user, ok := f.byEmail[email]; ok {
		return user, nil
	}
	return nil, nil
}

func (f *fakeUserRepo) GetUserByID(id uuid.UUID) (*models.User, error) {
	if user, ok := f.byID[id]; ok {
		return user, nil
	}
	return nil, nil
}

func (f *fakeUserRepo) DeleteUser(id uuid.UUID) error {
	delete(f.byID, id)
	for email, user := range f.byEmail {
		if user.ID == id {
			delete(f.byEmail, email)
		}
	}
	return nil
}

type fakeSessionRepo struct {
	session       *models.Session
	getErr        error
	deleteErr     error
	deletedID     uuid.UUID
}

func (f *fakeSessionRepo) CreateSession(session *models.Session) error {
	f.session = session
	return nil
}

func (f *fakeSessionRepo) GetSessionByID(id uuid.UUID) (*models.Session, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.session, nil
}

func (f *fakeSessionRepo) DeleteSession(id uuid.UUID) error {
	f.deletedID = id
	return f.deleteErr
}

func TestAuthServiceRegisterCreatesUserWithHashedPassword(t *testing.T) {
	userRepo := &fakeUserRepo{byEmail: map[string]*models.User{}, byID: map[uuid.UUID]*models.User{}}
	sessionRepo := &fakeSessionRepo{}
	service := services.NewAuthService(userRepo, sessionRepo)

	user, err := service.Register("test@example.com", "tester", "secret123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user == nil {
		t.Fatal("expected user, got nil")
	}

	if user.PassHash == "secret123" {
		t.Fatal("expected password to be hashed")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PassHash), []byte("secret123")); err != nil {
		t.Fatalf("expected valid bcrypt hash, got %v", err)
	}
}

func TestAuthServiceRegisterDuplicateEmail(t *testing.T) {
	existing := &models.User{ID: uuid.Must(uuid.NewV4()), Email: "test@example.com"}
	userRepo := &fakeUserRepo{
		byEmail: map[string]*models.User{"test@example.com": existing},
		byID:    map[uuid.UUID]*models.User{existing.ID: existing},
	}
	service := services.NewAuthService(userRepo, &fakeSessionRepo{})

	_, err := service.Register("test@example.com", "tester", "secret123")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestAuthServiceLoginSuccess(t *testing.T) {
	hashed, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	user := &models.User{
		ID:       uuid.Must(uuid.NewV4()),
		Email:    "test@example.com",
		UserName: "tester",
		PassHash: string(hashed),
	}

	service := services.NewAuthService(
		&fakeUserRepo{
			byEmail: map[string]*models.User{user.Email: user},
			byID:    map[uuid.UUID]*models.User{user.ID: user},
		},
		&fakeSessionRepo{},
	)

	found, err := service.Login("test@example.com", "secret123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if found.ID != user.ID {
		t.Fatalf("expected user id %s, got %s", user.ID, found.ID)
	}
}

func TestAuthServiceLoginInvalidPassword(t *testing.T) {
	hashed, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	user := &models.User{
		ID:       uuid.Must(uuid.NewV4()),
		Email:    "test@example.com",
		UserName: "tester",
		PassHash: string(hashed),
	}

	service := services.NewAuthService(
		&fakeUserRepo{
			byEmail: map[string]*models.User{user.Email: user},
			byID:    map[uuid.UUID]*models.User{user.ID: user},
		},
		&fakeSessionRepo{},
	)

	_, err = service.Login("test@example.com", "wrong")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestAuthServiceValidateSessionExpiredDeletesSession(t *testing.T) {
	sessionID := uuid.Must(uuid.NewV4())
	sessionRepo := &fakeSessionRepo{
		session: &models.Session{
			ID:        sessionID,
			UserID:    uuid.Must(uuid.NewV4()),
			ExpiresAt: time.Now().Add(-time.Hour),
		},
	}

	service := services.NewAuthService(&fakeUserRepo{}, sessionRepo)

	_, err := service.ValidateSession(sessionID)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if sessionRepo.deletedID != sessionID {
		t.Fatalf("expected deleted session id %s, got %s", sessionID, sessionRepo.deletedID)
	}
}

func TestAuthServiceLogoutReturnsDeleteError(t *testing.T) {
	sessionID := uuid.Must(uuid.NewV4())
	sessionRepo := &fakeSessionRepo{deleteErr: errors.New("delete failed")}
	service := services.NewAuthService(&fakeUserRepo{}, sessionRepo)

	err := service.Logout(sessionID)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
