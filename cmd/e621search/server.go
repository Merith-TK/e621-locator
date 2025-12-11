package main

import (
	"fmt"
	"log"

	"github.com/Merith-TK/e621-locator/internal/config"
	"github.com/Merith-TK/e621-locator/internal/database"
	"github.com/Merith-TK/e621-locator/internal/web"
)

func startWebServer(cfg *config.Config, addr string) error {
	fmt.Printf("E621 Locator - Web Server\n")
	fmt.Printf("Starting on %s\n", addr)
	fmt.Printf("Database: %s\n", cfg.DatabasePath)
	fmt.Printf("Image store: %s\n\n", cfg.ImageStorePath)

	// Open database
	db, err := database.Open(cfg.DatabasePath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Create and start web server
	server, err := web.NewServer(db, addr, cfg.ImageStorePath)
	if err != nil {
		return fmt.Errorf("failed to create web server: %w", err)
	}

	log.Printf("Server ready - open http://localhost%s in your browser", addr)
	return server.Start()
}
