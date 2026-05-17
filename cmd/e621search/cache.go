package main

import (
	"fmt"
	"os"

	"github.com/Merith-TK/e621-locator/internal/cache"
	"github.com/Merith-TK/e621-locator/internal/paths"
)

func updateCacheDatabase() error {
	fmt.Println("Updating e621 cache database...")

	cacheDBPath, err := paths.GetCacheDBPath()
	if err != nil {
		return fmt.Errorf("failed to get cache DB path: %w", err)
	}

	dumpsDir, err := paths.GetDumpsDir()
	if err != nil {
		return fmt.Errorf("failed to get dumps directory: %w", err)
	}

	cacheManager, err := cache.NewManager(cacheDBPath, dumpsDir)
	if err != nil {
		return fmt.Errorf("failed to create cache manager: %w", err)
	}

	// Remove old cache if it exists
	if _, err := os.Stat(cacheDBPath); err == nil {
		fmt.Println("Removing old cache database...")
		if err := os.Remove(cacheDBPath); err != nil {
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
