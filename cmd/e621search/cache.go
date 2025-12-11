package main

import (
	"fmt"
	"os"

	"github.com/Merith-TK/e621-locator/internal/cache"
)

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
