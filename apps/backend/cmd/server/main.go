package main

import (
	"log"
	"os"

	"url-shortener/internal/app"
)

func main() {
	// Set up logging format
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Create and initialize the application
	application, err := app.New()
	if err != nil {
		log.Fatalf("Failed to initialize application: %v", err)
	}

	// Ensure cleanup on exit
	defer func() {
		if err := application.Close(); err != nil {
			log.Printf("Error during application cleanup: %v", err)
		}
	}()

	// Run the application with graceful shutdown handling
	if err := application.Run(); err != nil {
		log.Printf("Application error: %v", err)
		os.Exit(1)
	}
}