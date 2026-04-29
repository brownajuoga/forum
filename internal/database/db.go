package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	"learn.zone01kisumu.ke/git/aabrown/forum/internal/utils"

	"github.com/gofrs/uuid/v5"
	_ "github.com/mattn/go-sqlite3"
)

func Connect() *sql.DB {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		root, _ := utils.FindModuleRoot()
		dbPath = filepath.Join(root, "internal", "database", "database.sqlite")
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal(err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	if _, err := db.Exec(`
		PRAGMA foreign_keys = ON; PRAGMA journal_mode = WAL;
	`); err != nil {
		log.Fatal(err)
	}

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			username TEXT UNIQUE NOT NULL,
			role TEXT NOT NULL DEFAULT 'user',
			password_hash TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY UNIQUE,
			user_id TEXT NOT NULL UNIQUE,
			expires_at DATETIME NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

			FOREIGN KEY (user_id) REFERENCES users(id)
		);

		CREATE TABLE IF NOT EXISTS posts (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			
			FOREIGN KEY (user_id) REFERENCES users(id)
		);

		CREATE TABLE IF NOT EXISTS comments (
			id TEXT PRIMARY KEY,
			post_id TEXT NOT NULL,
			user_id TEXT NOT NULL,
			parent_id TEXT,
			depth INT NOT NULL DEFAULT 0,
			content TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,

			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
			FOREIGN KEY (parent_id) REFERENCES comments(id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS categories (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL UNIQUE
		);

		CREATE TABLE IF NOT EXISTS post_categories (
			post_id TEXT NOT NULL,
			category_id TEXT NOT NULL,

			PRIMARY KEY (post_id, category_id),
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
			FOREIGN KEY (category_id) REFERENCES categories(id)
		);

		CREATE TABLE IF NOT EXISTS post_reactions (
			user_id TEXT NOT NULL,
			post_id TEXT NOT NULL,
			reaction_type TEXT NOT NULL CHECK(reaction_type IN ('like', 'dislike')),

			PRIMARY KEY (user_id, post_id),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS comment_reactions (
			user_id TEXT NOT NULL,
			comment_id TEXT NOT NULL,
			reaction_type TEXT NOT NULL CHECK(reaction_type IN ('like', 'dislike')),

			PRIMARY KEY (user_id, comment_id),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE
		);

	`); err != nil {
		log.Fatal(err)
	}

	createCategories(db)
	Seed(db)

	return db
}

func createCategories(db *sql.DB) {
	categories := []string{"General", "Tech", "Art & culture", "Food", "Travel", "Health & wellness", "Education", "Entertainment", "Sports", "Science"}

	for _, name := range categories {
		if _, err := db.Exec(`INSERT OR IGNORE INTO categories (id, name) VALUES (?, ?)`, uuid.Must(uuid.NewV4()), name); err != nil {
			log.Printf("Failed to insert category '%s': %v", name, err)
		}
	}
}
