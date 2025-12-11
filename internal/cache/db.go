package cache

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// CacheDB wraps the e621 cache database
type CacheDB struct {
	conn *sql.DB
	path string
}

// CachePost represents a post in the cache
type CachePost struct {
	ID           int64
	MD5          string
	UploaderID   int64
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Rating       string
	Width        int
	Height       int
	TagString    string // Space-separated tags
	LockedTags   string
	FavCount     int
	FileExt      string
	ParentID     *int64
	Source       string
	Score        int
	UpScore      int
	DownScore    int
	CommentCount int
	Description  string
	Duration     *float64
	FileSize     int64
	IsDeleted    bool
	IsPending    bool
	IsFlagged    bool
}

// CacheTag represents a tag definition
type CacheTag struct {
	ID        int64
	Name      string
	Category  int // 0=general, 1=artist, 3=copyright, 4=character, 5=species, 6=invalid, 7=meta, 8=lore
	PostCount int
}

// Open opens or creates the cache database
func Open(path string) (*CacheDB, error) {
	conn, err := sql.Open("sqlite3", path)
	if err != nil {
		return nil, fmt.Errorf("failed to open cache database: %w", err)
	}

	db := &CacheDB{
		conn: conn,
		path: path,
	}

	if err := db.createTables(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to create cache tables: %w", err)
	}

	return db, nil
}

// Close closes the cache database
func (db *CacheDB) Close() error {
	return db.conn.Close()
}

// createTables creates the cache database schema
func (db *CacheDB) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS cache_posts (
		id INTEGER PRIMARY KEY,
		md5 TEXT UNIQUE NOT NULL,
		uploader_id INTEGER,
		created_at DATETIME,
		updated_at DATETIME,
		rating TEXT,
		image_width INTEGER,
		image_height INTEGER,
		tag_string TEXT,
		locked_tags TEXT,
		fav_count INTEGER,
		file_ext TEXT,
		parent_id INTEGER,
		source TEXT,
		score INTEGER,
		up_score INTEGER,
		down_score INTEGER,
		comment_count INTEGER,
		description TEXT,
		duration REAL,
		file_size INTEGER,
		is_deleted BOOLEAN DEFAULT 0,
		is_pending BOOLEAN DEFAULT 0,
		is_flagged BOOLEAN DEFAULT 0
	);

	CREATE INDEX IF NOT EXISTS idx_cache_posts_md5 ON cache_posts(md5);
	CREATE INDEX IF NOT EXISTS idx_cache_posts_id ON cache_posts(id);

	CREATE TABLE IF NOT EXISTS cache_tags (
		id INTEGER PRIMARY KEY,
		name TEXT UNIQUE NOT NULL,
		category INTEGER,
		post_count INTEGER
	);

	CREATE INDEX IF NOT EXISTS idx_cache_tags_name ON cache_tags(name);
	CREATE INDEX IF NOT EXISTS idx_cache_tags_category ON cache_tags(category);

	CREATE TABLE IF NOT EXISTS cache_pools (
		id INTEGER PRIMARY KEY,
		name TEXT,
		description TEXT,
		post_count INTEGER
	);

	CREATE TABLE IF NOT EXISTS cache_tag_aliases (
		id INTEGER PRIMARY KEY,
		antecedent_name TEXT,
		consequent_name TEXT,
		status TEXT
	);

	CREATE TABLE IF NOT EXISTS cache_tag_implications (
		id INTEGER PRIMARY KEY,
		antecedent_name TEXT,
		consequent_name TEXT,
		status TEXT
	);

	CREATE TABLE IF NOT EXISTS cache_metadata (
		key TEXT PRIMARY KEY,
		value TEXT
	);
	`

	_, err := db.conn.Exec(schema)
	return err
}

// GetPostByMD5 looks up a post by its MD5 hash
func (db *CacheDB) GetPostByMD5(md5 string) (*CachePost, error) {
	post := &CachePost{}
	var parentID sql.NullInt64
	var duration sql.NullFloat64

	err := db.conn.QueryRow(`
		SELECT id, md5, uploader_id, created_at, updated_at, rating,
			image_width, image_height, tag_string, locked_tags, fav_count,
			file_ext, parent_id, source, score, up_score, down_score,
			comment_count, description, duration, file_size,
			is_deleted, is_pending, is_flagged
		FROM cache_posts
		WHERE md5 = ? AND is_deleted = 0
	`, md5).Scan(
		&post.ID, &post.MD5, &post.UploaderID, &post.CreatedAt, &post.UpdatedAt,
		&post.Rating, &post.Width, &post.Height, &post.TagString, &post.LockedTags,
		&post.FavCount, &post.FileExt, &parentID, &post.Source, &post.Score,
		&post.UpScore, &post.DownScore, &post.CommentCount, &post.Description,
		&duration, &post.FileSize, &post.IsDeleted, &post.IsPending, &post.IsFlagged,
	)

	if err == sql.ErrNoRows {
		return nil, nil // Not found
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query cache: %w", err)
	}

	if parentID.Valid {
		post.ParentID = &parentID.Int64
	}
	if duration.Valid {
		post.Duration = &duration.Float64
	}

	return post, nil
}

// GetTagByName looks up a tag by name
func (db *CacheDB) GetTagByName(name string) (*CacheTag, error) {
	tag := &CacheTag{}
	err := db.conn.QueryRow(`
		SELECT id, name, category, post_count
		FROM cache_tags
		WHERE name = ?
	`, name).Scan(&tag.ID, &tag.Name, &tag.Category, &tag.PostCount)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return tag, nil
}

// GetCacheDate gets when the cache was last updated
func (db *CacheDB) GetCacheDate() (*time.Time, error) {
	var dateStr string
	err := db.conn.QueryRow(`
		SELECT value FROM cache_metadata WHERE key = 'cache_date'
	`).Scan(&dateStr)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	cacheDate, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return nil, err
	}

	return &cacheDate, nil
}

// SetCacheDate sets when the cache was last updated
func (db *CacheDB) SetCacheDate(date time.Time) error {
	_, err := db.conn.Exec(`
		INSERT OR REPLACE INTO cache_metadata (key, value)
		VALUES ('cache_date', ?)
	`, date.Format("2006-01-02"))
	return err
}

// IsCacheStale checks if the cache is older than 30 days
func (db *CacheDB) IsCacheStale() (bool, error) {
	cacheDate, err := db.GetCacheDate()
	if err != nil {
		return false, err
	}
	if cacheDate == nil {
		return true, nil // No cache date means stale
	}

	age := time.Since(*cacheDate)
	return age > 30*24*time.Hour, nil
}
