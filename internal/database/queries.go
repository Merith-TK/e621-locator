package database

import (
	"database/sql"
	"fmt"
	"strings"
)

// PostWithTags represents a post with its associated tags
type PostWithTags struct {
	Post
	Tags []Tag
}

// TagWithCount represents a tag with usage count
type TagWithCount struct {
	Tag
	UsageCount int
}

// GetPostsPaginated returns posts with pagination
func (db *DB) GetPostsPaginated(limit, offset int) ([]PostWithTags, error) {
	query := `
		SELECT id, e621_post_id, md5_hash, original_filename, local_path, 
		       rating, score, fav_count, uploader_id, description, 
		       comment_count, created_at, updated_at
		FROM posts
		ORDER BY created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := db.conn.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []PostWithTags
	for rows.Next() {
		var p Post
		err := rows.Scan(&p.ID, &p.E621PostID, &p.MD5Hash, &p.OriginalFilename,
			&p.LocalPath, &p.Rating, &p.Score, &p.FavCount, &p.UploaderID,
			&p.Description, &p.CommentCount, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}

		// Get tags for this post
		tags, err := db.GetTagsForPost(p.ID)
		if err != nil {
			return nil, err
		}

		posts = append(posts, PostWithTags{Post: p, Tags: tags})
	}

	return posts, rows.Err()
}

// GetPostByIDWithTags returns a post with all its tags
func (db *DB) GetPostByIDWithTags(postID string) (*PostWithTags, error) {
	query := `
		SELECT id, e621_post_id, md5_hash, original_filename, local_path, 
		       rating, score, fav_count, uploader_id, description, 
		       comment_count, created_at, updated_at
		FROM posts
		WHERE id = ?
	`

	var p Post
	err := db.conn.QueryRow(query, postID).Scan(&p.ID, &p.E621PostID, &p.MD5Hash,
		&p.OriginalFilename, &p.LocalPath, &p.Rating, &p.Score, &p.FavCount,
		&p.UploaderID, &p.Description, &p.CommentCount, &p.CreatedAt, &p.UpdatedAt)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	tags, err := db.GetTagsForPost(p.ID)
	if err != nil {
		return nil, err
	}

	return &PostWithTags{Post: p, Tags: tags}, nil
}

// SearchPosts searches posts by tags and filters
func (db *DB) SearchPosts(tagNames []string, rating string, minScore int, limit, offset int) ([]PostWithTags, error) {
	// Start building the query
	query := `
		SELECT DISTINCT p.id, p.e621_post_id, p.md5_hash, p.original_filename, 
		       p.local_path, p.rating, p.score, p.fav_count, p.uploader_id, 
		       p.description, p.comment_count, p.created_at, p.updated_at
		FROM posts p
	`

	var conditions []string
	var args []interface{}

	// Add tag filtering if tags provided
	if len(tagNames) > 0 {
		query += `
			INNER JOIN post_tags pt ON p.id = pt.post_id
			INNER JOIN tags t ON pt.tag_id = t.id
		`
		placeholders := make([]string, len(tagNames))
		for i, tag := range tagNames {
			placeholders[i] = "?"
			args = append(args, tag)
		}
		conditions = append(conditions, fmt.Sprintf("t.name IN (%s)", strings.Join(placeholders, ",")))
	}

	// Add rating filter
	if rating != "" {
		conditions = append(conditions, "p.rating = ?")
		args = append(args, rating)
	}

	// Add score filter
	if minScore > 0 {
		conditions = append(conditions, "p.score >= ?")
		args = append(args, minScore)
	}

	// Add WHERE clause if we have conditions
	if len(conditions) > 0 {
		query += " WHERE " + strings.Join(conditions, " AND ")
	}

	// Add ordering and pagination
	query += " ORDER BY p.created_at DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []PostWithTags
	for rows.Next() {
		var p Post
		err := rows.Scan(&p.ID, &p.E621PostID, &p.MD5Hash, &p.OriginalFilename,
			&p.LocalPath, &p.Rating, &p.Score, &p.FavCount, &p.UploaderID,
			&p.Description, &p.CommentCount, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, err
		}

		tags, err := db.GetTagsForPost(p.ID)
		if err != nil {
			return nil, err
		}

		posts = append(posts, PostWithTags{Post: p, Tags: tags})
	}

	return posts, rows.Err()
}

// GetTagsByCategory returns tags grouped by category
func (db *DB) GetTagsByCategory(category int, limit int) ([]TagWithCount, error) {
	query := `
		SELECT t.id, t.name, t.category, COUNT(pt.post_id) as count
		FROM tags t
		LEFT JOIN post_tags pt ON t.id = pt.tag_id
		WHERE t.category = ?
		GROUP BY t.id, t.name, t.category
		ORDER BY count DESC
		LIMIT ?
	`

	rows, err := db.conn.Query(query, category, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []TagWithCount
	for rows.Next() {
		var t TagWithCount
		err := rows.Scan(&t.ID, &t.Name, &t.Category, &t.UsageCount)
		if err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}

	return tags, rows.Err()
}

// GetPopularTags returns the most used tags
func (db *DB) GetPopularTags(limit int) ([]TagWithCount, error) {
	query := `
		SELECT t.id, t.name, t.category, COUNT(pt.post_id) as count
		FROM tags t
		INNER JOIN post_tags pt ON t.id = pt.tag_id
		GROUP BY t.id, t.name, t.category
		ORDER BY count DESC
		LIMIT ?
	`

	rows, err := db.conn.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tags []TagWithCount
	for rows.Next() {
		var t TagWithCount
		err := rows.Scan(&t.ID, &t.Name, &t.Category, &t.UsageCount)
		if err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}

	return tags, rows.Err()
}

// GetTotalPostCount returns the total number of posts
func (db *DB) GetTotalPostCount() (int, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM posts").Scan(&count)
	return count, err
}

// DeletePost deletes a post and its associated data
func (db *DB) DeletePost(postID string) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete from post_tags
	if _, err := tx.Exec("DELETE FROM post_tags WHERE post_id = ?", postID); err != nil {
		return err
	}

	// Delete from post_sources
	if _, err := tx.Exec("DELETE FROM post_sources WHERE post_id = ?", postID); err != nil {
		return err
	}

	// Delete from post_pools
	if _, err := tx.Exec("DELETE FROM post_pools WHERE post_id = ?", postID); err != nil {
		return err
	}

	// Delete from relationships
	if _, err := tx.Exec("DELETE FROM relationships WHERE parent_id = ? OR child_id = ?", postID, postID); err != nil {
		return err
	}

	// Delete the post itself
	if _, err := tx.Exec("DELETE FROM posts WHERE id = ?", postID); err != nil {
		return err
	}

	return tx.Commit()
}
