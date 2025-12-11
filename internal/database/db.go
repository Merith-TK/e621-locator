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
	ID               string // Either e621 post ID as string, or "locN" for local-only files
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

// Tag represents a tag definition (copied from e621_cache)
type Tag struct {
	ID        int64
	Name      string
	Category  int // 0=general, 1=artist, 3=copyright, 4=character, 5=species, 6=invalid, 7=meta, 8=lore
	PostCount int
}

// PostTag represents a tag association for a post
type PostTag struct {
	PostID int64
	TagID  int64
}

// Source represents a source URL for a post
type Source struct {
	ID     int64
	PostID int64
	URL    string
}

// Pool represents a pool definition (copied from e621_cache)
type Pool struct {
	ID          int64
	Name        string
	Description string
	PostCount   int
}

// PostPool represents a pool association for a post
type PostPool struct {
	ID     int64
	PostID int64
	PoolID int64
}

// TagAlias represents a tag alias (old name -> new name)
type TagAlias struct {
	ID             int64
	AntecedentName string
	ConsequentName string
	Status         string
}

// TagImplication represents a tag implication (tag A implies tag B)
type TagImplication struct {
	ID             int64
	AntecedentName string
	ConsequentName string
	Status         string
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
	-- Metadata tables (copied from e621_cache, full reference data)
	CREATE TABLE IF NOT EXISTS tags (
		id INTEGER PRIMARY KEY,
		name TEXT UNIQUE NOT NULL,
		category INTEGER,
		post_count INTEGER
	);

	CREATE INDEX IF NOT EXISTS idx_tags_name ON tags(name);
	CREATE INDEX IF NOT EXISTS idx_tags_category ON tags(category);

	CREATE TABLE IF NOT EXISTS pools (
		id INTEGER PRIMARY KEY,
		name TEXT,
		description TEXT,
		post_count INTEGER
	);

	CREATE TABLE IF NOT EXISTS tag_aliases (
		id INTEGER PRIMARY KEY,
		antecedent_name TEXT,
		consequent_name TEXT,
		status TEXT
	);

	CREATE TABLE IF NOT EXISTS tag_implications (
		id INTEGER PRIMARY KEY,
		antecedent_name TEXT,
		consequent_name TEXT,
		status TEXT
	);

	-- User's post data (only for local images)
	-- id is TEXT: either e621 post ID as string, or "locN" for local-only files
	CREATE TABLE IF NOT EXISTS posts (
		id TEXT PRIMARY KEY,
		e621_post_id INTEGER,
		md5_hash TEXT UNIQUE NOT NULL,
		original_filename TEXT NOT NULL,
		local_path TEXT NOT NULL,
		rating TEXT NOT NULL,
		score INTEGER DEFAULT 0,
		fav_count INTEGER DEFAULT 0,
		uploader_id INTEGER,
		description TEXT,
		comment_count INTEGER DEFAULT 0,
		created_at DATETIME,
		updated_at DATETIME,
		indexed_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_posts_md5 ON posts(md5_hash);
	CREATE INDEX IF NOT EXISTS idx_posts_e621_id ON posts(e621_post_id);

	-- Post-tag associations (many-to-many)
	CREATE TABLE IF NOT EXISTS post_tags (
		post_id INTEGER NOT NULL,
		tag_id INTEGER NOT NULL,
		PRIMARY KEY (post_id, tag_id),
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
		FOREIGN KEY (tag_id) REFERENCES tags(id)
	);

	CREATE INDEX IF NOT EXISTS idx_post_tags_post_id ON post_tags(post_id);
	CREATE INDEX IF NOT EXISTS idx_post_tags_tag_id ON post_tags(tag_id);

	-- Post sources
	CREATE TABLE IF NOT EXISTS post_sources (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		url TEXT NOT NULL,
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_post_sources_post_id ON post_sources(post_id);

	-- Post-pool associations
	CREATE TABLE IF NOT EXISTS post_pools (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		pool_id INTEGER NOT NULL,
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
		FOREIGN KEY (pool_id) REFERENCES pools(id)
	);

	CREATE INDEX IF NOT EXISTS idx_post_pools_post_id ON post_pools(post_id);
	CREATE INDEX IF NOT EXISTS idx_post_pools_pool_id ON post_pools(pool_id);

	-- Post relationships (parent/child)
	CREATE TABLE IF NOT EXISTS relationships (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		post_id INTEGER NOT NULL,
		parent_id INTEGER,
		child_id INTEGER,
		FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
	);

	CREATE INDEX IF NOT EXISTS idx_relationships_post_id ON relationships(post_id);
	CREATE INDEX IF NOT EXISTS idx_relationships_parent_id ON relationships(parent_id);
	CREATE INDEX IF NOT EXISTS idx_relationships_child_id ON relationships(child_id);

	-- Metadata about database state
	CREATE TABLE IF NOT EXISTS metadata (
		key TEXT PRIMARY KEY,
		value TEXT
	);
	`

	_, err := db.conn.Exec(schema)
	return err
}
