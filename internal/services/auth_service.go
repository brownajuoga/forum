package services

import (
    "errors"
    "time"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
    "learn.zone01kisumu.ke/git/aabrown/forum/internal/repositories"
    "github.com/gofrs/uuid/v5"
    "golang.org/x/crypto/bcrypt"
)

type AuthService struct {
    userRepo    repositories.UserRepository
    sessionRepo repositories.SessionRepository
}

func NewAuthService(userRepo repositories.UserRepository, sessionRepo repositories.SessionRepository) *AuthService {
    // Add nil checks
    if userRepo == nil {
        panic("userRepo cannot be nil")
    }
    if sessionRepo == nil {
        panic("sessionRepo cannot be nil")
    }
    
    return &AuthService{
        userRepo:    userRepo,
        sessionRepo: sessionRepo,
    }
}

// Register a new user
func (s *AuthService) Register(email, username, password string) (*models.User, error) {
    // Add safety check
    if s.userRepo == nil {
        return nil, errors.New("userRepository not initialized")
    }
    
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

    // Generate user ID
    userID, err := uuid.NewV4()
    if err != nil {
        return nil, errors.New("failed to generate user ID")
    }

    // Create user
    user := &models.User{
        ID:        userID,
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

// authenticates a user and creates a session
func (s *AuthService) Login(email, password string) (*models.User, *models.Session, error) {
    // Add safety check
    if s.userRepo == nil {
        return nil, nil, errors.New("userRepository not initialized")
    }
    if s.sessionRepo == nil {
        return nil, nil, errors.New("sessionRepository not initialized")
    }
    
    // Get user by email
    user, err := s.userRepo.GetUserByEmail(email)
    if err != nil {
        return nil, nil, errors.New("invalid email or password")
    }
    if user == nil {
        return nil, nil, errors.New("invalid email or password")
    }

    // Check password
    err = bcrypt.CompareHashAndPassword([]byte(user.PassHash), []byte(password))
    if err != nil {
        return nil, nil, errors.New("invalid email or password")
    }

    // Generate session ID
    sessionID, err := uuid.NewV4()
    if err != nil {
        return nil, nil, errors.New("failed to generate session ID")
    }

    // Create new session
    session := &models.Session{
        ID:        sessionID,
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

// Deletes a session
func (s *AuthService) Logout(sessionID uuid.UUID) error {
    if s.sessionRepo == nil {
        return errors.New("sessionRepository not initialized")
    }
    return s.sessionRepo.DeleteSession(sessionID)
}

// checks if a session is valid
func (s *AuthService) ValidateSession(sessionID uuid.UUID) (*models.Session, error) {
    if s.sessionRepo == nil {
        return nil, errors.New("sessionRepository not initialized")
    }
    
    session, err := s.sessionRepo.GetSessionByID(sessionID)
    if err != nil {
        return nil, errors.New("invalid session")
    }
    if session == nil {
        return nil, errors.New("session not found")
    }

    if session.ExpiresAt.Before(time.Now()) {
        s.sessionRepo.DeleteSession(sessionID)
        return nil, errors.New("session expired")
    }

    return session, nil
}

func (s *AuthService) GetUserByID(userID uuid.UUID) (*models.User, error) {
    if s.userRepo == nil {
        return nil, errors.New("userRepository not initialized")
    }
    return s.userRepo.GetUserByID(userID)
}