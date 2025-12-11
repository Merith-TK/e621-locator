package database

import (
	"database/sql"
	"fmt"
)

// CopyMetadataFromCache copies metadata tables from cache database to local database
func (db *DB) CopyMetadataFromCache(cacheDBPath string) error {
	// Attach the cache database
	_, err := db.conn.Exec(fmt.Sprintf("ATTACH DATABASE '%s' AS cache", cacheDBPath))
	if err != nil {
		return fmt.Errorf("failed to attach cache database: %w", err)
	}
	defer db.conn.Exec("DETACH DATABASE cache")

	fmt.Println("Copying metadata from cache to local database...")

	// Check if metadata already copied
	var tagCount int
	err = db.conn.QueryRow("SELECT COUNT(*) FROM tags").Scan(&tagCount)
	if err != nil && err != sql.ErrNoRows {
		return fmt.Errorf("failed to check tags: %w", err)
	}

	if tagCount > 0 {
		fmt.Println("  ℹ️  Metadata already present, skipping copy")
		return nil
	}

	// Copy tags
	fmt.Println("  Copying tags...")
	_, err = db.conn.Exec(`
		INSERT INTO tags (id, name, category, post_count)
		SELECT id, name, category, post_count FROM cache.cache_tags
	`)
	if err != nil {
		return fmt.Errorf("failed to copy tags: %w", err)
	}

	// Get count
	db.conn.QueryRow("SELECT COUNT(*) FROM tags").Scan(&tagCount)
	fmt.Printf("    ✅ Copied %d tags\n", tagCount)

	// Copy pools (if exists in cache)
	fmt.Println("  Copying pools...")
	var poolCount int
	_, err = db.conn.Exec(`
		INSERT OR IGNORE INTO pools (id, name, description, post_count)
		SELECT id, name, description, post_count FROM cache.cache_pools
	`)
	if err == nil {
		db.conn.QueryRow("SELECT COUNT(*) FROM pools").Scan(&poolCount)
		fmt.Printf("    ✅ Copied %d pools\n", poolCount)
	} else {
		fmt.Println("    ⚠️  Pools table not found in cache, skipping")
	}

	// Copy tag aliases
	fmt.Println("  Copying tag aliases...")
	var aliasCount int
	_, err = db.conn.Exec(`
		INSERT OR IGNORE INTO tag_aliases (id, antecedent_name, consequent_name, status)
		SELECT id, antecedent_name, consequent_name, status FROM cache.cache_tag_aliases
	`)
	if err == nil {
		db.conn.QueryRow("SELECT COUNT(*) FROM tag_aliases").Scan(&aliasCount)
		fmt.Printf("    ✅ Copied %d tag aliases\n", aliasCount)
	} else {
		fmt.Println("    ⚠️  Tag aliases not found in cache, skipping")
	}

	// Copy tag implications
	fmt.Println("  Copying tag implications...")
	var implicationCount int
	_, err = db.conn.Exec(`
		INSERT OR IGNORE INTO tag_implications (id, antecedent_name, consequent_name, status)
		SELECT id, antecedent_name, consequent_name, status FROM cache.cache_tag_implications
	`)
	if err == nil {
		db.conn.QueryRow("SELECT COUNT(*) FROM tag_implications").Scan(&implicationCount)
		fmt.Printf("    ✅ Copied %d tag implications\n", implicationCount)
	} else {
		fmt.Println("    ⚠️  Tag implications not found in cache, skipping")
	}

	fmt.Println("✅ Metadata copy complete!")
	return nil
}

// HasMetadata checks if metadata tables are populated
func (db *DB) HasMetadata() (bool, error) {
	var count int
	err := db.conn.QueryRow("SELECT COUNT(*) FROM tags").Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
