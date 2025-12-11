package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// DB wraps the SQLite database connection
type DB struct {
	conn *sql.DB
}

// Post represents a stored e621 post with local file information
type Post struct {
	ID               int64
	E621PostID       int64
	MD5Hash          string
	OriginalFilename string
	LocalPath        string
	Rating           string
	Score            int
	FavCount         int
	UploaderID       int64
	UploaderName     string
	Description      string
	HasNotes         bool
	CommentCount     int
	CreatedAt        time.Time
	UpdatedAt        time.Time
	IndexedAt        time.Time
}

// Tag represents a tag associated with a post
type Tag struct {
	ID       int64
	PostID   int64
	Category string // general, artist, copyright, character, species, invalid, meta, lore
	Name     string
}

// Source represents a source URL for a post
type Source struct {
	ID     int64
	PostID int64
	URL    string
}

// Pool represents a pool that a post belongs to
type Pool struct {
	ID        int64
	PostID    int64
	PoolID    int64
	PoolOrder int // order within the pool if known
}

// Relationship represents parent/child relationships between posts
type Relationship struct {
	ID                int64
	PostID            int64
	ParentID          *int64 // nullable
	ChildID           *int64 // nullable
	HasChildren       bool
	HasActiveChildren bool
}

// Open opens or creates the SQLite database
func Open(path string) (*DB, error) {
	conn, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &DB{conn: conn}

	if err := db.createTables(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return db, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.conn.Close()
}

// createTables creates the database schema if it doesn't exist
func (db *DB) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS posts (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		e621_post_id INTEGER UNIQUE NOT NULL,
		md5_hash TEXT UNIQUE NOT NULL,
		original_filename TEXT NOT NULL,
		local_path TEXT NOT NULL,
		rating TEXT NOT NULL,
		score INTEGER DEFAULT 0,
		fav_count INTEGER DEFAULT 0,
		uploader_id INTEGER,
		uploader_name TEXT,
		description TEXT,
		has_notes BOOLEAN DEFAULT 0,
		comment_count INTEGER DEFAULT 0,
		created_at DATETIME,
		updated_at DATETIME,
		indexed_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_posts_md5 ON posts(md5_hash);
	CREATE INDEX IF NOT EXISTS idx_posts_e621_id ON posts(e621_post_id);

	CREATE TABLE IF NOT EXISTS tags (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		category TEXT NOT NULL,
		name TEXT NOT NULL,
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_tags_post_id ON tags(post_id);
	CREATE INDEX IF NOT EXISTS idx_tags_name ON tags(name);
	CREATE INDEX IF NOT EXISTS idx_tags_category ON tags(category);

	CREATE TABLE IF NOT EXISTS sources (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		url TEXT NOT NULL,
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_sources_post_id ON sources(post_id);

	CREATE TABLE IF NOT EXISTS pools (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		pool_id INTEGER NOT NULL,
		pool_order INTEGER,
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_pools_post_id ON pools(post_id);
	CREATE INDEX IF NOT EXISTS idx_pools_pool_id ON pools(pool_id);

	CREATE TABLE IF NOT EXISTS relationships (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		parent_id INTEGER,
		child_id INTEGER,
		has_children BOOLEAN DEFAULT 0,
		has_active_children BOOLEAN DEFAULT 0,
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_relationships_post_id ON relationships(post_id);
	CREATE INDEX IF NOT EXISTS idx_relationships_parent_id ON relationships(parent_id);
	CREATE INDEX IF NOT EXISTS idx_relationships_child_id ON relationships(child_id);
	`

	_, err := db.conn.Exec(schema)
	return err
}
