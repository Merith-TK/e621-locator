package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Merith-TK/e621-locator/internal/cache"
	"github.com/Merith-TK/e621-locator/internal/config"
	"github.com/Merith-TK/e621-locator/internal/database"
	"github.com/Merith-TK/e621-locator/internal/hasher"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Parse command line flags
	dryRun := flag.Bool("dry-run", false, "Don't move files, just report what would be done")
	dryRunShort := flag.Bool("n", false, "Don't move files, just report what would be done (short)")
	copyFiles := flag.Bool("copy-files", false, "Copy files instead of moving them")
	updateCache := flag.Bool("update-cache", false, "Force update of e621 cache database")
	srv := flag.Bool("srv", false, "Start web GUI server")
	srvAddr := flag.String("addr", ":8080", "Web server address (default :8080)")
	flag.Parse()

	isDryRun := *dryRun || *dryRunShort
	shouldCopy := *copyFiles

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// If starting web server
	if *srv {
		return startWebServer(cfg, *srvAddr)
	}

	// Handle cache update
	if *updateCache {
		return updateCacheDatabase()
	}

	// Determine import path
	importPath := "./import"
	if flag.NArg() > 0 {
		importPath = flag.Arg(0)
	}

	// Configuration already loaded above

	fmt.Printf("E621 Locator v1.0\n")
	fmt.Printf("Import path: %s\n", importPath)
	fmt.Printf("Database: %s\n", cfg.DatabasePath)
	fmt.Printf("Cache: e621_cache.db\n")
	fmt.Printf("Image store: %s\n", cfg.ImageStorePath)
	if isDryRun {
		fmt.Printf("DRY RUN MODE - Files will not be moved\n")
	}
	fmt.Println()

	// Initialize cache
	cacheManager, err := cache.NewManager("e621_cache.db", ".reference/db_dumps")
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
		if err := db.CopyMetadataFromCache("e621_cache.db"); err != nil {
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

type Stats struct {
	Matched  int
	NotFound int
	Skipped  int
	Errors   int
}

func updateCacheDatabase() error {
	fmt.Println("Updating e621 cache database...")
	cacheManager, err := cache.NewManager("e621_cache.db", ".reference/db_dumps")
	if err != nil {
		return fmt.Errorf("failed to create cache manager: %w", err)
	}

	// Remove old cache if it exists
	if _, err := os.Stat("e621_cache.db"); err == nil {
		fmt.Println("Removing old cache database...")
		if err := os.Remove("e621_cache.db"); err != nil {
			return fmt.Errorf("failed to remove old cache: %w", err)
		}
	}

	// Initialize new cache
	if err := cacheManager.InitializeCache(); err != nil {
		return fmt.Errorf("failed to initialize cache: %w", err)
	}

	fmt.Println("✅ Cache update complete!")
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

	if cachePost == nil {
		fmt.Printf("  ❓ Not found in e621 database\n")
		stats.NotFound++
		return nil
	}

	fmt.Printf("  ✅ Found: e621 post #%d\n", cachePost.ID)

	// Prepare file paths
	originalFilename := filepath.Base(filePath)
	ext := filepath.Ext(filePath)
	newFilename := fmt.Sprintf("%d_%s%s", cachePost.ID, md5Hash, ext)
	newPath := filepath.Join(cfg.ImageStorePath, newFilename)

	// Parse tags from tag_string
	tagNames := strings.Fields(cachePost.TagString) // Split space-separated tags

	// Resolve tag IDs
	tagIDs, err := db.ResolveTagIDs(tagNames)
	if err != nil {
		return fmt.Errorf("failed to resolve tag IDs: %w", err)
	}

	fmt.Printf("  🏷️  Tags: %d found\n", len(tagIDs))

	// Parse sources (space or newline separated)
	var sources []string
	if cachePost.Source != "" {
		sources = strings.Fields(cachePost.Source)
	}

	// Create post record
	dbPost := &database.Post{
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

	// Note: Pools would need to be parsed from a separate cache table
	// For now, leaving empty
	var poolIDs []int64

	if !dryRun {
		// Copy or move file to storage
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
			fmt.Printf("  📁 Moved to: %s\n", newPath)
		}

		// Only insert into database if not already there
		if existingPost == nil {
			// Insert into database
			if err := db.InsertPost(dbPost, tagIDs, sources, poolIDs, cachePost.ParentID); err != nil {
				// Try to rollback file operation on error
				if copyFiles {
					_ = os.Remove(newPath)
				} else {
					_ = os.Rename(newPath, filePath)
				}
				return fmt.Errorf("failed to insert into database: %w", err)
			}
			fmt.Printf("  💾 Saved to database\n")
		} else {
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
