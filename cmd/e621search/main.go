package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Merith-TK/e621-locator/internal/config"
	"github.com/Merith-TK/e621-locator/internal/paths"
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
	showPaths := flag.Bool("show-paths", false, "Show where data files are stored")
	srv := flag.Bool("srv", false, "Start web GUI server")
	srvAddr := flag.String("addr", ":3080", "Web server address (default :3080)")
	flag.Parse()

	isDryRun := *dryRun || *dryRunShort
	shouldCopy := *copyFiles

	// Show paths if requested
	if *showPaths {
		return showDataPaths()
	}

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

	// Run the import process
	return runImport(cfg, importPath, isDryRun, shouldCopy)
}

func showDataPaths() error {
	fmt.Println("E621 Locator - Data Paths")
	fmt.Println("=" + "========================")
	fmt.Println()

	userDataDir, err := paths.GetUserDataDir()
	if err != nil {
		return fmt.Errorf("failed to get user data directory: %w", err)
	}
	fmt.Printf("User Data Directory: %s\n", userDataDir)

	cacheDBPath, err := paths.GetCacheDBPath()
	if err != nil {
		return fmt.Errorf("failed to get cache DB path: %w", err)
	}
	fmt.Printf("Cache Database:      %s\n", cacheDBPath)

	dumpsDir, err := paths.GetDumpsDir()
	if err != nil {
		return fmt.Errorf("failed to get dumps directory: %w", err)
	}
	fmt.Printf("Database Dumps:      %s\n", dumpsDir)

	fmt.Println()
	fmt.Println("Working Directory Data (per-project):")
	fmt.Printf("Local Database:      .e621search.sql (current directory)\n")
	fmt.Printf("Image Store:         .e621search/ (current directory)\n")

	return nil
}
