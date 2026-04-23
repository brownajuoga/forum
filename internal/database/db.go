package database

import (
    "database/sql"
    "log"
    "os"
    
    _ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init() error {
    dbPath := os.Getenv("DB_PATH")
    if dbPath == "" {
        dbPath = "./forum.db"
    }
    
    var err error
    DB, err = sql.Open("sqlite3", dbPath)
    if err != nil {
        return err
    }
    
    if err = DB.Ping(); err != nil {
        return err
    }
    
    // Enable foreign keys
    _, err = DB.Exec("PRAGMA foreign_keys = ON")
    if err != nil {
        return err
    }
    
    // Create tables
    if err = createTables(); err != nil {
        return err
    }
    
    log.Println("Database initialized successfully")
    return nil
}

func createTables() error {
    queries := []string{
        `CREATE TABLE IF NOT EXISTS users (
            id TEXT PRIMARY KEY,
            email TEXT UNIQUE NOT NULL,
            username TEXT UNIQUE NOT NULL,
            role TEXT NOT NULL DEFAULT 'user',
            password_hash TEXT NOT NULL,
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
        )`,
        `CREATE TABLE IF NOT EXISTS sessions (
            id TEXT PRIMARY KEY,
            user_id TEXT NOT NULL,
            expires_at DATETIME NOT NULL,
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
        )`,
        `CREATE TABLE IF NOT EXISTS categories (
            id TEXT PRIMARY KEY,
            name TEXT UNIQUE NOT NULL
        )`,
        `CREATE TABLE IF NOT EXISTS posts (
            id TEXT PRIMARY KEY,
            user_id TEXT NOT NULL,
            title TEXT NOT NULL,
            content TEXT NOT NULL,
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
        )`,
        `CREATE TABLE IF NOT EXISTS post_categories (
            post_id TEXT NOT NULL,
            category_id TEXT NOT NULL,
            PRIMARY KEY (post_id, category_id),
            FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
            FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
        )`,
        `CREATE TABLE IF NOT EXISTS comments (
            id TEXT PRIMARY KEY,
            post_id TEXT NOT NULL,
            user_id TEXT NOT NULL,
            parent_id TEXT,
            depth INTEGER DEFAULT 0,
            content TEXT NOT NULL,
            created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
            FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
            FOREIGN KEY (parent_id) REFERENCES comments(id) ON DELETE CASCADE
        )`,
        `CREATE TABLE IF NOT EXISTS post_reactions (
            user_id TEXT NOT NULL,
            post_id TEXT NOT NULL,
            reaction_type TEXT NOT NULL CHECK (reaction_type IN ('like', 'dislike')),
            PRIMARY KEY (user_id, post_id),
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
            FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
        )`,
        `CREATE TABLE IF NOT EXISTS comment_reactions (
            user_id TEXT NOT NULL,
            comment_id TEXT NOT NULL,
            reaction_type TEXT NOT NULL CHECK (reaction_type IN ('like', 'dislike')),
            PRIMARY KEY (user_id, comment_id),
            FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
            FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE
        )`,
    }
    
    for _, query := range queries {
        if _, err := DB.Exec(query); err != nil {
            return err
        }
    }
    
    // Seed default categories
    categories := []string{"General", "Technology", "Sports", "Gaming", "Music", "Other"}
    for _, name := range categories {
        DB.Exec("INSERT OR IGNORE INTO categories (id, name) VALUES (?, ?)", 
            uuid.New().String(), name)
    }
    
    return nil
}

func Close() error {
    return DB.Close()
}