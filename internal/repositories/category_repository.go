package repositories

import (
	"database/sql"
	"github.com/gofrs/uuid/v5"
	"learn.zone01kisumu.ke/git/aabrown/forum/internal/models"
)

type CategoryRepositoryImpl struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) CategoryRepository {
	return &CategoryRepositoryImpl{db: db}
}

func (r *CategoryRepositoryImpl) ListAllCategories() ([]*models.Category, error) {
	query := `SELECT id, name FROM categories ORDER BY name`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*models.Category
	for rows.Next() {
		c := &models.Category{}
		err := rows.Scan(&c.ID, &c.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

func (r *CategoryRepositoryImpl) GetCategoryByID(id uuid.UUID) (*models.Category, error) {
	query := `SELECT id, name FROM categories WHERE id = ?`
	row := r.db.QueryRow(query, id.String())

	c := &models.Category{}
	err := row.Scan(&c.ID, &c.Name)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// creates a new category
func (r *CategoryRepositoryImpl) CreateCategory(name string) (*models.Category, error) {
	id, err := uuid.NewV4()
	if err != nil {
		return nil, err
	}
	query := `INSERT INTO categories (id, name) VALUES (?, ?)`
	_, err = r.db.Exec(query, id.String(), name)
	if err != nil {
		return nil, err
	}
	return &models.Category{ID: id, Name: name}, nil
}

// adds a category to a post
func (r *CategoryRepositoryImpl) AddCategoryToPost(postID, categoryID uuid.UUID) error {
	query := `INSERT OR IGNORE INTO post_categories (post_id, category_id) VALUES (?, ?)`
	_, err := r.db.Exec(query, postID.String(), categoryID.String())
	return err
}

// returns all categories for a post
func (r *CategoryRepositoryImpl) GetCategoriesByPost(postID uuid.UUID) ([]*models.Category, error) {
	query := `
		SELECT c.id, c.name 
		FROM categories c
		JOIN post_categories pc ON pc.category_id = c.id
		WHERE pc.post_id = ?
	`
	rows, err := r.db.Query(query, postID.String())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []*models.Category
	for rows.Next() {
		c := &models.Category{}
		err := rows.Scan(&c.ID, &c.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}
