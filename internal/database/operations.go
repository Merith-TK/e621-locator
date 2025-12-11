package database

import (
	"database/sql"
	"fmt"
)

// InsertPost inserts a new post and all related data into the database
func (db *DB) InsertPost(post *Post, tags []Tag, sources []Source, pools []Pool, relationship *Relationship) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Insert post
	result, err := tx.Exec(`
		INSERT INTO posts (
			e621_post_id, md5_hash, original_filename, local_path,
			rating, score, fav_count, uploader_id, uploader_name,
			description, has_notes, comment_count, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		post.E621PostID, post.MD5Hash, post.OriginalFilename, post.LocalPath,
		post.Rating, post.Score, post.FavCount, post.UploaderID, post.UploaderName,
		post.Description, post.HasNotes, post.CommentCount, post.CreatedAt, post.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to insert post: %w", err)
	}

	postID, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get post ID: %w", err)
	}

	// Insert tags
	for _, tag := range tags {
		_, err := tx.Exec(`
			INSERT INTO tags (post_id, category, name) VALUES (?, ?, ?)
		`, postID, tag.Category, tag.Name)
		if err != nil {
			return fmt.Errorf("failed to insert tag: %w", err)
		}
	}

	// Insert sources
	for _, source := range sources {
		_, err := tx.Exec(`
			INSERT INTO sources (post_id, url) VALUES (?, ?)
		`, postID, source.URL)
		if err != nil {
			return fmt.Errorf("failed to insert source: %w", err)
		}
	}

	// Insert pools
	for _, pool := range pools {
		_, err := tx.Exec(`
			INSERT INTO pools (post_id, pool_id) VALUES (?, ?)
		`, postID, pool.PoolID)
		if err != nil {
			return fmt.Errorf("failed to insert pool: %w", err)
		}
	}

	// Insert relationship if provided
	if relationship != nil {
		_, err := tx.Exec(`
			INSERT INTO relationships (post_id, parent_id, has_children, has_active_children)
			VALUES (?, ?, ?, ?)
		`, postID, relationship.ParentID, relationship.HasChildren, relationship.HasActiveChildren)
		if err != nil {
			return fmt.Errorf("failed to insert relationship: %w", err)
		}

		// Insert child relationships
		if relationship.ChildID != nil {
			_, err := tx.Exec(`
				INSERT INTO relationships (post_id, child_id)
				VALUES (?, ?)
			`, postID, relationship.ChildID)
			if err != nil {
				return fmt.Errorf("failed to insert child relationship: %w", err)
			}
		}
	}

	return tx.Commit()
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
	err := db.conn.QueryRow(`
		SELECT id, e621_post_id, md5_hash, original_filename, local_path,
			rating, score, fav_count, uploader_id, uploader_name,
			description, has_notes, comment_count, created_at, updated_at, indexed_at
		FROM posts WHERE md5_hash = ?
	`, md5Hash).Scan(
		&post.ID, &post.E621PostID, &post.MD5Hash, &post.OriginalFilename, &post.LocalPath,
		&post.Rating, &post.Score, &post.FavCount, &post.UploaderID, &post.UploaderName,
		&post.Description, &post.HasNotes, &post.CommentCount, &post.CreatedAt, &post.UpdatedAt, &post.IndexedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return post, nil
}

// GetTagsForPost retrieves all tags for a post
func (db *DB) GetTagsForPost(postID int64) ([]Tag, error) {
	rows, err := db.conn.Query(`
		SELECT id, post_id, category, name FROM tags WHERE post_id = ?
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []Tag
	for rows.Next() {
		var tag Tag
		if err := rows.Scan(&tag.ID, &tag.PostID, &tag.Category, &tag.Name); err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}
	return tags, rows.Err()
}
