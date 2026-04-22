package services

import (
	"errors"
	"time"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo    repositories.UserRepository
	sessionRepo repositories.SessionRepository
}

func NewAuthService(userRepo repositories.UserRepository, sessionRepo repositories.SessionRepository) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
	}
}

// Register a new user
func (s *AuthService) Register(email, username, password string) (*models.User, error) {
	// Check if email exists
	existingUser, _ := s.userRepo.GetUserByEmail(email)
	if existingUser != nil {
		return nil, errors.New("email already registered")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user
	user := &models.User{
		ID:        uuid.New(),
		Email:     email,
		UserName:  username,
		Role:      "user",
		PassHash:  string(hashedPassword),
		CreatedAt: time.Now(),
	}

	err = s.userRepo.CreateUser(user)
	if err != nil {
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

// Login authenticates a user and creates a session
func (s *AuthService) Login(email, password string) (*models.User, *models.Session, error) {
	// Get user by email
	user, err := s.userRepo.GetUserByEmail(email)
	if err != nil {
		return nil, nil, errors.New("invalid email or password")
	}

	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.PassHash), []byte(password))
	if err != nil {
		return nil, nil, errors.New("invalid email or password")
	}

	// Create new session
	session := &models.Session{
		ID:        uuid.New(),
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(24 * time.Hour),
		CreatedAt: time.Now(),
	}

	err = s.sessionRepo.CreateSession(session)
	if err != nil {
		return nil, nil, errors.New("failed to create session")
	}

	return user, session, nil
}

// Logout- deletes a session
func (s *AuthService) Logout(sessionID uuid.UUID) error {
	return s.sessionRepo.DeleteSession(sessionID)
}

// ValidateSession
func (s *AuthService) ValidateSession(sessionID uuid.UUID) (*models.Session, error) {
	session, err := s.sessionRepo.GetSessionByID(sessionID)
	if err != nil {
		return nil, errors.New("invalid session")
	}

	if session.ExpiresAt.Before(time.Now()) {
		s.sessionRepo.DeleteSession(sessionID)
		return nil, errors.New("session expired")
	}

	return session, nil
}

func (s *AuthService) GetUserByID(userID uuid.UUID) (*models.User, error) {
	return s.userRepo.GetUserByID(userID)
}