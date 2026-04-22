package repositories

import (
	"database/sql"

	"github.com/google/uuid"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
)

type UserRepo struct {
	db *sql.DB
}

func NewUserRepo(db *sql.DB) *UserRepo {
	return &UserRepo{
		db: db,
	}
}

func (ur *UserRepo) CreateUser(user *models.User) error {
	user_id := uuid.New().String()
	_, err := ur.db.Exec(`
		INSERT INTO users (id, email, username, role, password_hash) VALUES (?,?,?,?,?)
	`, user_id, user.Email, user.UserName, user.Role, user.PassHash)
	return err
}

func (ur *UserRepo) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	
	err := ur.db.QueryRow(`
		SELECT 	id,
				email,
				username,
				role,
				password_hash,
				created_at
		FROM users WHERE email = ?
	`, email).Scan(
		&user.ID,
		&user.Email,
		&user.UserName,
		&user.Role,
		&user.PassHash,
		&user.CreatedAt,
	)
	if err != nil {return nil, err}
	
	return &user, nil
}

func (ur *UserRepo) GetUserByID(id uuid.UUID) (*models.User, error) {
	var user models.User

	err := ur.db.QueryRow(`
		SELECT 	id,
				email,
				username,
				role,
				password_hash,
				created_at
		
		FROM users WHERE id = ?
	`, id).Scan(
		&user.ID,
		&user.Email,
		&user.UserName,
		&user.Role,
		&user.PassHash,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}