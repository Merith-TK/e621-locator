package cache

import (
	"compress/gzip"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// ImportCSVs imports all CSV files into the cache database
func (db *CacheDB) ImportCSVs(csvDir string, date time.Time) error {
	dateStr := date.Format("2006-01-02")

	fmt.Println("Importing e621 database cache...")

	// Import tags first (needed for tag category lookup)
	tagsFile := filepath.Join(csvDir, fmt.Sprintf("tags-%s.csv", dateStr))
	if err := db.importTags(tagsFile); err != nil {
		return fmt.Errorf("failed to import tags: %w", err)
	}

	// Import tag aliases (optional)
	aliasesFile := filepath.Join(csvDir, fmt.Sprintf("tag_aliases-%s.csv", dateStr))
	if _, err := os.Stat(aliasesFile); err == nil {
		if err := db.importTagAliases(aliasesFile); err != nil {
			fmt.Printf("Warning: failed to import tag aliases: %v\n", err)
		}
	}

	// Import tag implications (optional)
	implicationsFile := filepath.Join(csvDir, fmt.Sprintf("tag_implications-%s.csv", dateStr))
	if _, err := os.Stat(implicationsFile); err == nil {
		if err := db.importTagImplications(implicationsFile); err != nil {
			fmt.Printf("Warning: failed to import tag implications: %v\n", err)
		}
	}

	// Import pools (optional - might not exist in dumps)
	poolsFile := filepath.Join(csvDir, fmt.Sprintf("pools-%s.csv", dateStr))
	if _, err := os.Stat(poolsFile); err == nil {
		if err := db.importPools(poolsFile); err != nil {
			fmt.Printf("Warning: failed to import pools: %v\n", err)
		}
	}

	// Import posts
	postsFile := filepath.Join(csvDir, fmt.Sprintf("posts-%s.csv", dateStr))
	if err := db.importPosts(postsFile); err != nil {
		return fmt.Errorf("failed to import posts: %w", err)
	}

	// Set cache date
	if err := db.SetCacheDate(date); err != nil {
		return fmt.Errorf("failed to set cache date: %w", err)
	}

	fmt.Println("✅ Import complete!")
	return nil
}

// importTags imports the tags CSV
func (db *CacheDB) importTags(filename string) error {
	fmt.Printf("Importing tags from %s...\n", filepath.Base(filename))

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header
	if _, err := reader.Read(); err != nil {
		return err
	}

	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO cache_tags (id, name, category, post_count)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	count := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		// Parse: id, name, category, post_count
		id, _ := strconv.ParseInt(record[0], 10, 64)
		category, _ := strconv.Atoi(record[2])
		postCount, _ := strconv.Atoi(record[3])

		if _, err := stmt.Exec(id, record[1], category, postCount); err != nil {
			return err
		}

		count++
		if count%50000 == 0 {
			fmt.Printf("  Imported %d tags...\n", count)
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	fmt.Printf("  ✅ Imported %d tags\n", count)
	return nil
}

// importPosts imports the posts CSV
func (db *CacheDB) importPosts(filename string) error {
	fmt.Printf("Importing posts from %s... (this may take a while)\n", filepath.Base(filename))

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true    // Handle malformed quotes
	reader.FieldsPerRecord = -1 // Variable fields (some may have empty descriptions)

	// Skip header
	if _, err := reader.Read(); err != nil {
		return err
	}

	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO cache_posts (
			id, md5, uploader_id, created_at, updated_at, rating,
			image_width, image_height, tag_string, locked_tags, fav_count,
			file_ext, parent_id, source, score, up_score, down_score,
			comment_count, description, duration, file_size,
			is_deleted, is_pending, is_flagged
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	count := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Printf("Warning: skipping malformed row: %v\n", err)
			continue
		}

		// Ensure we have enough fields
		if len(record) < 28 {
			continue
		}

		post, err := parsePostRecord(record)
		if err != nil {
			fmt.Printf("Warning: failed to parse post: %v\n", err)
			continue
		}

		_, err = stmt.Exec(
			post.ID, post.MD5, post.UploaderID, post.CreatedAt, post.UpdatedAt,
			post.Rating, post.Width, post.Height, post.TagString, post.LockedTags,
			post.FavCount, post.FileExt, post.ParentID, post.Source, post.Score,
			post.UpScore, post.DownScore, post.CommentCount, post.Description,
			post.Duration, post.FileSize, post.IsDeleted, post.IsPending, post.IsFlagged,
		)
		if err != nil {
			return fmt.Errorf("failed to insert post %d: %w", post.ID, err)
		}

		count++
		if count%10000 == 0 {
			fmt.Printf("  Imported %d posts...\n", count)
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	fmt.Printf("  ✅ Imported %d posts\n", count)
	return nil
}

// parsePostRecord parses a CSV record into a CachePost
func parsePostRecord(record []string) (*CachePost, error) {
	// CSV format:
	// 0=id, 1=uploader_id, 2=created_at, 3=md5, 4=source, 5=rating, 6=image_width, 7=image_height,
	// 8=tag_string, 9=locked_tags, 10=fav_count, 11=file_ext, 12=parent_id, 13=change_seq,
	// 14=approver_id, 15=file_size, 16=comment_count, 17=description, 18=duration, 19=updated_at,
	// 20=is_deleted, 21=is_pending, 22=is_flagged, 23=score, 24=up_score, 25=down_score,
	// 26=is_rating_locked, 27=is_status_locked, 28=is_note_locked

	id, _ := strconv.ParseInt(record[0], 10, 64)
	uploaderID, _ := strconv.ParseInt(record[1], 10, 64)
	createdAt, _ := time.Parse("2006-01-02 15:04:05.999999", record[2])
	updatedAt, _ := time.Parse("2006-01-02 15:04:05.999999", record[19])
	width, _ := strconv.Atoi(record[6])
	height, _ := strconv.Atoi(record[7])
	favCount, _ := strconv.Atoi(record[10])
	fileSize, _ := strconv.ParseInt(record[15], 10, 64)
	commentCount, _ := strconv.Atoi(record[16])
	score, _ := strconv.Atoi(record[23])
	upScore, _ := strconv.Atoi(record[24])
	downScore, _ := strconv.Atoi(record[25])

	post := &CachePost{
		ID:           id,
		MD5:          record[3],
		UploaderID:   uploaderID,
		CreatedAt:    createdAt,
		UpdatedAt:    updatedAt,
		Rating:       record[5],
		Width:        width,
		Height:       height,
		TagString:    record[8],
		LockedTags:   record[9],
		FavCount:     favCount,
		FileExt:      record[11],
		Source:       record[4],
		Score:        score,
		UpScore:      upScore,
		DownScore:    downScore,
		CommentCount: commentCount,
		Description:  record[17],
		FileSize:     fileSize,
		IsDeleted:    parseBool(record[20]),
		IsPending:    parseBool(record[21]),
		IsFlagged:    parseBool(record[22]),
	}

	// Parse nullable fields
	if record[12] != "" {
		parentID, _ := strconv.ParseInt(record[12], 10, 64)
		post.ParentID = &parentID
	}

	if record[18] != "" {
		duration, _ := strconv.ParseFloat(record[18], 64)
		post.Duration = &duration
	}

	return post, nil
}

// parseBool parses CSV boolean fields (t/f)
func parseBool(s string) bool {
	return strings.ToLower(s) == "t" || s == "true" || s == "1"
}

// importTagAliases imports the tag_aliases CSV
func (db *CacheDB) importTagAliases(filename string) error {
	fmt.Printf("Importing tag aliases from %s...\n", filepath.Base(filename))

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header
	if _, err := reader.Read(); err != nil {
		return err
	}

	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO cache_tag_aliases (id, antecedent_name, consequent_name, status)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	count := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		// Parse: id, antecedent_name, consequent_name, created_at, status
		id, _ := strconv.ParseInt(record[0], 10, 64)
		status := record[4]
		if status == "" {
			status = "active"
		}

		if _, err := stmt.Exec(id, record[1], record[2], status); err != nil {
			return err
		}

		count++
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	fmt.Printf("  ✅ Imported %d tag aliases\n", count)
	return nil
}

// importTagImplications imports the tag_implications CSV
func (db *CacheDB) importTagImplications(filename string) error {
	fmt.Printf("Importing tag implications from %s...\n", filepath.Base(filename))

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	// Skip header
	if _, err := reader.Read(); err != nil {
		return err
	}

	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO cache_tag_implications (id, antecedent_name, consequent_name, status)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	count := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		// Parse: id, antecedent_name, consequent_name, created_at, status
		id, _ := strconv.ParseInt(record[0], 10, 64)
		status := record[4]
		if status == "" {
			status = "active"
		}

		if _, err := stmt.Exec(id, record[1], record[2], status); err != nil {
			return err
		}

		count++
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	fmt.Printf("  ✅ Imported %d tag implications\n", count)
	return nil
}

// importPools imports the pools CSV (if available)
func (db *CacheDB) importPools(filename string) error {
	fmt.Printf("Importing pools from %s...\n", filepath.Base(filename))

	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.LazyQuotes = true

	// Skip header
	if _, err := reader.Read(); err != nil {
		return err
	}

	tx, err := db.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO cache_pools (id, name, description, post_count)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	count := 0
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue // Skip malformed rows
		}

		if len(record) < 4 {
			continue
		}

		// Parse: id, name, description, post_count (simplified)
		id, _ := strconv.ParseInt(record[0], 10, 64)
		postCount, _ := strconv.Atoi(record[3])

		if _, err := stmt.Exec(id, record[1], record[2], postCount); err != nil {
			continue // Skip errors
		}

		count++
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	fmt.Printf("  ✅ Imported %d pools\n", count)
	return nil
}

// ExtractGZ extracts a .gz file to the same directory
func ExtractGZ(gzPath string) (string, error) {
	outputPath := strings.TrimSuffix(gzPath, ".gz")

	// Check if already extracted
	if _, err := os.Stat(outputPath); err == nil {
		fmt.Printf("  ℹ️  Already extracted: %s\n", filepath.Base(outputPath))
		return outputPath, nil
	}

	fmt.Printf("  Extracting: %s...\n", filepath.Base(gzPath))

	gzFile, err := os.Open(gzPath)
	if err != nil {
		return "", err
	}
	defer gzFile.Close()

	gzReader, err := gzip.NewReader(gzFile)
	if err != nil {
		return "", err
	}
	defer gzReader.Close()

	outFile, err := os.Create(outputPath)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	if _, err := io.Copy(outFile, gzReader); err != nil {
		return "", err
	}

	fmt.Printf("  ✅ Extracted: %s\n", filepath.Base(outputPath))
	return outputPath, nil
}
