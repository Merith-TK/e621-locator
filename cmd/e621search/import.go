package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Merith-TK/e621-locator/internal/cache"
	"github.com/Merith-TK/e621-locator/internal/config"
	"github.com/Merith-TK/e621-locator/internal/database"
	"github.com/Merith-TK/e621-locator/internal/hasher"
	"github.com/Merith-TK/e621-locator/internal/paths"
)

// Stats tracks import statistics
type Stats struct {
	Matched  int
	NotFound int
	Skipped  int
	Errors   int
}

// runImport executes the import process
func runImport(cfg *config.Config, importPath string, isDryRun, shouldCopy bool) error {
	fmt.Printf("E621 Locator v1.0\n")
	fmt.Printf("Import path: %s\n", importPath)
	fmt.Printf("Database: %s\n", cfg.DatabasePath)

	cacheDBPath, err := paths.GetCacheDBPath()
	if err != nil {
		return fmt.Errorf("failed to get cache DB path: %w", err)
	}
	fmt.Printf("Cache: %s\n", cacheDBPath)

	fmt.Printf("Image store: %s\n", cfg.ImageStorePath)
	if isDryRun {
		fmt.Printf("DRY RUN MODE - Files will not be moved\n")
	}
	fmt.Println()

	// Initialize cache
	dumpsDir, err := paths.GetDumpsDir()
	if err != nil {
		return fmt.Errorf("failed to get dumps directory: %w", err)
	}

	cacheManager, err := cache.NewManager(cacheDBPath, dumpsDir)
	if err != nil {
		return fmt.Errorf("failed to create cache manager: %w", err)
	}

	cacheDB, err := cacheManager.EnsureCache()
	if err != nil {
		return fmt.Errorf("failed to initialize cache: %w", err)
	}
	defer cacheDB.Close()

	// Open local database
	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Check if metadata needs to be copied from cache
	hasMetadata, err := db.HasMetadata()
	if err != nil {
		return fmt.Errorf("failed to check metadata: %w", err)
	}

	if !hasMetadata {
		fmt.Println("Copying metadata from cache to local database...")
		if err := db.CopyMetadataFromCache(cacheDBPath); err != nil {
			return fmt.Errorf("failed to copy metadata: %w", err)
		}
		fmt.Println()
	}

	// Create image store directory if it doesn't exist
	if !isDryRun {
		if err := os.MkdirAll(cfg.ImageStorePath, 0755); err != nil {
			return fmt.Errorf("failed to create image store directory: %w", err)
		}
	}

	// Get all image files from import directory
	imageFiles, err := hasher.GetImageFiles(importPath)
	if err != nil {
		return fmt.Errorf("failed to get image files: %w", err)
	}

	fmt.Printf("Found %d image files to process\n\n", len(imageFiles))

	// Process each file
	stats := &Stats{}
	for i, filePath := range imageFiles {
		fmt.Printf("[%d/%d] Processing: %s\n", i+1, len(imageFiles), filepath.Base(filePath))

		if err := processFile(filePath, db, cacheDB, cfg, isDryRun, shouldCopy, stats); err != nil {
			fmt.Printf("  ❌ Error: %v\n", err)
			stats.Errors++
			continue
		}
	}

	// Print summary
	fmt.Println("\n" + "============================================================")
	fmt.Printf("Processing complete!\n")
	fmt.Printf("  Matched:     %d\n", stats.Matched)
	fmt.Printf("  Not found:   %d\n", stats.NotFound)
	fmt.Printf("  Skipped:     %d\n", stats.Skipped)
	fmt.Printf("  Errors:      %d\n", stats.Errors)
	fmt.Printf("  Total:       %d\n", len(imageFiles))

	return nil
}

func processFile(filePath string, db *database.DB, cacheDB *cache.CacheDB, cfg *config.Config, dryRun bool, copyFiles bool, stats *Stats) error {
	// Calculate MD5 hash
	md5Hash, err := hasher.CalculateMD5(filePath)
	if err != nil {
		return fmt.Errorf("failed to calculate MD5: %w", err)
	}

	fmt.Printf("  MD5: %s\n", md5Hash)

	// Check if already in local database
	existingPost, err := db.GetPostByMD5(md5Hash)
	if err != nil {
		return fmt.Errorf("failed to check database: %w", err)
	}

	if existingPost != nil {
		// Post exists in database - check if file exists
		if _, err := os.Stat(existingPost.LocalPath); err == nil {
			// File exists, skip
			fmt.Printf("  ⏭️  Already in database, skipping\n")
			stats.Skipped++
			return nil
		}
		// File is missing, we'll recreate it below
		fmt.Printf("  ⚠️  In database but file missing, recreating file...\n")
	}

	// Look up in cache
	cachePost, err := cacheDB.GetPostByMD5(md5Hash)
	if err != nil {
		return fmt.Errorf("cache lookup failed: %w", err)
	}

	// Prepare file paths
	originalFilename := filepath.Base(filePath)
	ext := filepath.Ext(filePath)

	var newFilename string
	var dbPost *database.Post
	var tagIDs []int64
	var sources []string
	var poolIDs []int64
	var parentID *int64

	if cachePost == nil {
		// Local-only file - not in e621 database
		fmt.Printf("  📁 Local file (not in e621 database)\n")

		// For local files, InsertPost will generate a "locN" ID
		// We just need to set E621PostID to 0 to indicate it's local
		newFilename = fmt.Sprintf("local_%s%s", md5Hash, ext) // Temporary name, will be renamed after getting locN
		newPath := filepath.Join(cfg.ImageStorePath, newFilename)

		dbPost = &database.Post{
			E621PostID:       0, // 0 indicates local-only file
			MD5Hash:          md5Hash,
			OriginalFilename: originalFilename,
			LocalPath:        newPath,
			Rating:           "u", // Unknown rating for local files
			Score:            0,
			FavCount:         0,
			UploaderID:       0,
			Description:      "",
			CommentCount:     0,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		}

		tagIDs = []int64{} // No tags for local files initially
		sources = []string{}
		poolIDs = []int64{}
		parentID = nil
	} else {
		// e621 file - found in cache
		fmt.Printf("  ✅ Found: e621 post #%d\n", cachePost.ID)

		newFilename = fmt.Sprintf("%d_%s%s", cachePost.ID, md5Hash, ext)
		newPath := filepath.Join(cfg.ImageStorePath, newFilename)

		// Parse tags from tag_string
		tagNames := strings.Fields(cachePost.TagString) // Split space-separated tags

		// Resolve tag IDs
		tagIDs, err = db.ResolveTagIDs(tagNames)
		if err != nil {
			return fmt.Errorf("failed to resolve tag IDs: %w", err)
		}

		fmt.Printf("  🏷️  Tags: %d found\n", len(tagIDs))

		// Parse sources (space or newline separated)
		if cachePost.Source != "" {
			sources = strings.Fields(cachePost.Source)
		}

		dbPost = &database.Post{
			E621PostID:       cachePost.ID,
			MD5Hash:          md5Hash,
			OriginalFilename: originalFilename,
			LocalPath:        newPath,
			Rating:           cachePost.Rating,
			Score:            cachePost.Score,
			FavCount:         cachePost.FavCount,
			UploaderID:       cachePost.UploaderID,
			Description:      cachePost.Description,
			CommentCount:     cachePost.CommentCount,
			CreatedAt:        cachePost.CreatedAt,
			UpdatedAt:        cachePost.UpdatedAt,
		}

		poolIDs = []int64{} // Pools would need separate cache table
		parentID = cachePost.ParentID
	}

	newPath := dbPost.LocalPath

	if !dryRun {
		// Only insert into database if not already there
		if existingPost == nil {
			// Insert into database first (this sets dbPost.ID)
			if err := db.InsertPost(dbPost, tagIDs, sources, poolIDs, parentID); err != nil {
				return fmt.Errorf("failed to insert into database: %w", err)
			}
			fmt.Printf("  � Saved to database with ID: %s\n", dbPost.ID)

			// For local files, update the filename with the generated locN ID
			if dbPost.E621PostID == 0 {
				correctFilename := fmt.Sprintf("%s_%s%s", dbPost.ID, md5Hash, ext)
				correctPath := filepath.Join(cfg.ImageStorePath, correctFilename)
				dbPost.LocalPath = correctPath
				newPath = correctPath
			}
		}

		// Now copy or move file to final location
		if copyFiles {
			// Copy file
			input, err := os.ReadFile(filePath)
			if err != nil {
				return fmt.Errorf("failed to read file: %w", err)
			}
			if err := os.WriteFile(newPath, input, 0644); err != nil {
				return fmt.Errorf("failed to copy file: %w", err)
			}
			fmt.Printf("  📁 Copied to: %s\n", newPath)
		} else {
			// Move file
			if err := os.Rename(filePath, newPath); err != nil {
				return fmt.Errorf("failed to move file: %w", err)
			}
			fmt.Printf("  � Moved to: %s\n", newPath)
		}

		if existingPost != nil {
			fmt.Printf("  💾 Database entry already exists\n")
		}
	} else {
		if copyFiles {
			fmt.Printf("  📁 Would copy to: %s\n", newPath)
		} else {
			fmt.Printf("  📁 Would move to: %s\n", newPath)
		}
		if existingPost == nil {
			fmt.Printf("  💾 Would save to database\n")
		} else {
			fmt.Printf("  💾 Database entry already exists\n")
		}
	}

	stats.Matched++
	return nil
}
