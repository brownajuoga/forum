package repositories

import (
	"database/sql"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"

	"github.com/gofrs/uuid/v5"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) CreateUser(user *models.User) error {
	_, err := r.db.Exec(
		"INSERT INTO users (id, email, username, role, password_hash, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		user.ID.String(),
		user.Email,
		user.UserName,
		user.Role,
		user.PassHash,
		user.CreatedAt,
	)
	return err
}

func (r *userRepository) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	var id string

	err := r.db.QueryRow(
		"SELECT id, email, username, role, password_hash, created_at FROM users WHERE email = ?",
		email,
	).Scan(&id, &user.Email, &user.UserName, &user.Role, &user.PassHash, &user.CreatedAt)
	
	if err != nil {
		return nil, err
	}

	user.ID, err = uuid.FromString(id)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) GetUserByID(id uuid.UUID) (*models.User, error) {
	var user models.User
	var userID string

	err := r.db.QueryRow(
		"SELECT id, email, username, role, password_hash, created_at FROM users WHERE id = ?",
		id.String(),
	).Scan(&userID, &user.Email, &user.UserName, &user.Role, &user.PassHash, &user.CreatedAt)
	
	if err != nil {
		return nil, err
	}

	user.ID, err = uuid.FromString(userID)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) DeleteUser(id uuid.UUID) error {
	_, err := r.db.Exec(`
		DELETE FROM users WHERE id = ?
	`, id.String())
	if err != nil {
		return err
	}
	return nil
}