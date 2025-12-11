package cache

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// Manager handles cache lifecycle operations
type Manager struct {
	cacheDB       *CacheDB
	cachePath     string
	dumpsDir      string
	downloadsPath string
}

// NewManager creates a new cache manager
func NewManager(cacheDBPath, dumpsDir string) (*Manager, error) {
	downloadsPath := getDownloadsPath()

	return &Manager{
		cachePath:     cacheDBPath,
		dumpsDir:      dumpsDir,
		downloadsPath: downloadsPath,
	}, nil
}

// EnsureCache ensures the cache database exists and is initialized
func (m *Manager) EnsureCache() (*CacheDB, error) {
	// Check if cache database exists
	if _, err := os.Stat(m.cachePath); os.IsNotExist(err) {
		fmt.Println("Cache database not found, initializing...")
		if err := m.InitializeCache(); err != nil {
			return nil, fmt.Errorf("failed to initialize cache: %w", err)
		}
	}

	// Open cache database
	db, err := Open(m.cachePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open cache: %w", err)
	}

	// Check if cache is stale
	isStale, err := db.IsCacheStale()
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to check cache staleness: %w", err)
	}

	if isStale {
		cacheDate, _ := db.GetCacheDate()
		if cacheDate != nil {
			fmt.Printf("⚠️  Cache is out of date (last updated: %s)\n", cacheDate.Format("2006-01-02"))
		} else {
			fmt.Printf("⚠️  Cache has no date information\n")
		}
		fmt.Println("   Consider updating with: e621search --update-cache")
	}

	return db, nil
}

// InitializeCache initializes the cache by finding and importing CSV files
func (m *Manager) InitializeCache() error {
	// Create dumps directory if it doesn't exist
	if err := os.MkdirAll(m.dumpsDir, 0755); err != nil {
		return fmt.Errorf("failed to create dumps directory: %w", err)
	}

	// Try to find CSV files for today or recent dates
	today := time.Now()
	var foundDate *time.Time
	
	// Check last 7 days for files
	for i := 0; i < 7; i++ {
		checkDate := today.AddDate(0, 0, -i)
		if m.hasRequiredFiles(checkDate) {
			foundDate = &checkDate
			break
		}
	}

	if foundDate == nil {
		return fmt.Errorf("required CSV files not found. Please download them from e621.net/db_export/")
	}

	fmt.Printf("Found database dump files for: %s\n", foundDate.Format("2006-01-02"))

	// Extract .gz files if needed
	if err := m.extractFiles(*foundDate); err != nil {
		return fmt.Errorf("failed to extract files: %w", err)
	}

	// Create and import into cache database
	db, err := Open(m.cachePath)
	if err != nil {
		return fmt.Errorf("failed to create cache database: %w", err)
	}
	defer db.Close()

	// Import CSVs
	if err := db.ImportCSVs(m.dumpsDir, *foundDate); err != nil {
		return fmt.Errorf("failed to import CSVs: %w", err)
	}

	// Clean up CSV files to save space (keep .gz files)
	fmt.Println("Cleaning up extracted CSV files...")
	m.cleanupCSVs(*foundDate)

	return nil
}

// hasRequiredFiles checks if required files exist for a given date
func (m *Manager) hasRequiredFiles(date time.Time) bool {
	dateStr := date.Format("2006-01-02")
	requiredFiles := []string{
		fmt.Sprintf("posts-%s.csv.gz", dateStr),
		fmt.Sprintf("tags-%s.csv.gz", dateStr),
	}

	// Check in dumps directory first
	for _, filename := range requiredFiles {
		path := filepath.Join(m.dumpsDir, filename)
		if _, err := os.Stat(path); err == nil {
			continue // Found in dumps
		}

		// Check in Downloads folder
		downloadsPath := filepath.Join(m.downloadsPath, filename)
		if _, err := os.Stat(downloadsPath); err != nil {
			return false // Not found anywhere
		}

		// Copy from Downloads to dumps
		fmt.Printf("Copying %s from Downloads...\n", filename)
		if err := copyFile(downloadsPath, path); err != nil {
			fmt.Printf("  Warning: failed to copy: %v\n", err)
			return false
		}
		fmt.Printf("  ✅ Copied to: %s\n", path)
	}

	return true
}

// extractFiles extracts .gz files for a given date
func (m *Manager) extractFiles(date time.Time) error {
	dateStr := date.Format("2006-01-02")
	files := []string{
		fmt.Sprintf("posts-%s.csv.gz", dateStr),
		fmt.Sprintf("tags-%s.csv.gz", dateStr),
	}

	fmt.Println("\nExtracting compressed files...")
	for _, filename := range files {
		gzPath := filepath.Join(m.dumpsDir, filename)
		if _, err := ExtractGZ(gzPath); err != nil {
			return fmt.Errorf("failed to extract %s: %w", filename, err)
		}
	}

	return nil
}

// cleanupCSVs removes extracted CSV files to save space
func (m *Manager) cleanupCSVs(date time.Time) {
	dateStr := date.Format("2006-01-02")
	files := []string{
		fmt.Sprintf("posts-%s.csv", dateStr),
		fmt.Sprintf("tags-%s.csv", dateStr),
		fmt.Sprintf("tag_aliases-%s.csv", dateStr),
		fmt.Sprintf("tag_implications-%s.csv", dateStr),
	}

	for _, filename := range files {
		path := filepath.Join(m.dumpsDir, filename)
		if err := os.Remove(path); err == nil {
			fmt.Printf("  Removed: %s\n", filename)
		}
	}
}

// getDownloadsPath returns the user's Downloads directory
func getDownloadsPath() string {
	var home string
	if runtime.GOOS == "windows" {
		home = os.Getenv("USERPROFILE")
	} else {
		home = os.Getenv("HOME")
	}

	return filepath.Join(home, "Downloads")
}

// copyFile copies a file from src to dst
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	if _, err := io.Copy(destFile, sourceFile); err != nil {
		return err
	}

	return destFile.Sync()
}
