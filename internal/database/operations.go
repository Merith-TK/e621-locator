package database

import (
	"database/sql"
	"fmt"
	"strings"
)

// InsertPost inserts a new post and all related data into the database
func (db *DB) InsertPost(post *Post, tagIDs []int64, sources []string, poolIDs []int64, parentID *int64) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Determine the post ID
	var postID string
	if post.E621PostID > 0 {
		// Use e621 post ID as string
		postID = fmt.Sprintf("%d", post.E621PostID)
	} else {
		// Generate a local ID by finding the next available locN number
		var maxLocalNum int
		err := tx.QueryRow(`
			SELECT COALESCE(MAX(CAST(SUBSTR(id, 4) AS INTEGER)), 0)
			FROM posts
			WHERE id LIKE 'loc%'
		`).Scan(&maxLocalNum)
		if err != nil {
			return fmt.Errorf("failed to get next local ID: %w", err)
		}
		postID = fmt.Sprintf("loc%d", maxLocalNum+1)
	}

	// Set the ID on the post object
	post.ID = postID

	// Insert post with explicit ID
	_, err = tx.Exec(`
		INSERT INTO posts (
			id, e621_post_id, md5_hash, original_filename, local_path,
			rating, score, fav_count, uploader_id,
			description, comment_count, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		postID, post.E621PostID, post.MD5Hash, post.OriginalFilename, post.LocalPath,
		post.Rating, post.Score, post.FavCount, post.UploaderID,
		post.Description, post.CommentCount, post.CreatedAt, post.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert post: %w", err)
	}

	// Insert post-tag associations
	for _, tagID := range tagIDs {
		_, err := tx.Exec(`
			INSERT INTO post_tags (post_id, tag_id) VALUES (?, ?)
		`, postID, tagID)
		if err != nil {
			return fmt.Errorf("failed to insert post_tag: %w", err)
		}
	}

	// Insert sources
	for _, url := range sources {
		if url == "" {
			continue
		}
		_, err := tx.Exec(`
			INSERT INTO post_sources (post_id, url) VALUES (?, ?)
		`, postID, url)
		if err != nil {
			return fmt.Errorf("failed to insert source: %w", err)
		}
	}

	// Insert pool associations
	for _, poolID := range poolIDs {
		_, err := tx.Exec(`
			INSERT INTO post_pools (post_id, pool_id) VALUES (?, ?)
		`, postID, poolID)
		if err != nil {
			return fmt.Errorf("failed to insert post_pool: %w", err)
		}
	}

	// Insert relationship if parent exists
	if parentID != nil {
		_, err := tx.Exec(`
			INSERT INTO relationships (post_id, parent_id)
			VALUES (?, ?)
		`, postID, parentID)
		if err != nil {
			return fmt.Errorf("failed to insert relationship: %w", err)
		}
	}

	return tx.Commit()
}

// ResolveTagIDs resolves tag names to their IDs from the tags table
func (db *DB) ResolveTagIDs(tagNames []string) ([]int64, error) {
	if len(tagNames) == 0 {
		return nil, nil
	}

	// Build placeholders for IN clause
	placeholders := strings.Repeat("?,", len(tagNames))
	placeholders = placeholders[:len(placeholders)-1] // Remove trailing comma

	query := fmt.Sprintf(`
		SELECT id FROM tags WHERE name IN (%s)
	`, placeholders)

	// Convert tagNames to []interface{} for query
	args := make([]interface{}, len(tagNames))
	for i, name := range tagNames {
		args[i] = name
	}

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tagIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		tagIDs = append(tagIDs, id)
	}

	return tagIDs, rows.Err()
}

// PostExists checks if a post with the given MD5 hash already exists
func (db *DB) PostExists(md5Hash string) (bool, error) {
	var exists bool
	err := db.conn.QueryRow(`
		SELECT EXISTS(SELECT 1 FROM posts WHERE md5_hash = ?)
	`, md5Hash).Scan(&exists)
	return exists, err
}

// GetPostByMD5 retrieves a post by its MD5 hash
func (db *DB) GetPostByMD5(md5Hash string) (*Post, error) {
	post := &Post{}
	var e621PostID sql.NullInt64

	err := db.conn.QueryRow(`
		SELECT id, e621_post_id, md5_hash, original_filename, local_path,
			rating, score, fav_count, uploader_id,
			description, comment_count, created_at, updated_at, indexed_at
		FROM posts WHERE md5_hash = ?
	`, md5Hash).Scan(
		&post.ID, &e621PostID, &post.MD5Hash, &post.OriginalFilename, &post.LocalPath,
		&post.Rating, &post.Score, &post.FavCount, &post.UploaderID,
		&post.Description, &post.CommentCount, &post.CreatedAt, &post.UpdatedAt, &post.IndexedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if e621PostID.Valid {
		post.E621PostID = e621PostID.Int64
	}

	return post, nil
}

// GetTagsForPost retrieves all tags for a post (with tag info from tags table)
func (db *DB) GetTagsForPost(postID string) ([]Tag, error) {
	rows, err := db.conn.Query(`
		SELECT t.id, t.name, t.category, t.post_count
		FROM tags t
		JOIN post_tags pt ON t.id = pt.tag_id
		WHERE pt.post_id = ?
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []Tag
	for rows.Next() {
		var tag Tag
		if err := rows.Scan(&tag.ID, &tag.Name, &tag.Category, &tag.PostCount); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}

// GetPostCount returns the total number of posts in the database
func (db *DB) GetPostCount() (int, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM posts").Scan(&count)
	return count, err
}
