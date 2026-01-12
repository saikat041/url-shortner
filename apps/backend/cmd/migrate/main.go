package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"

	"url-shortener/internal/config"
	"url-shortener/internal/migration"
)

func loadMigrationsFromDirectory(dir string) ([]migration.Migration, error) {
	return migration.LoadMigrationsFromDirectory(dir)
}

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Get command from arguments
	command := "migrate"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	log.Printf("Migration tool starting...")
	log.Printf("Environment: %s", cfg.App.Environment)
	log.Printf("Database URL: %s", maskDatabaseURL(cfg.GetDatabaseURL()))

	// Connect to database
	ctx := context.Background()
	db, err := pgxpool.New(ctx, cfg.GetDatabaseURL())
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test connection
	if err := db.Ping(ctx); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	// Load migrations from the migrations directory
	migrations, err := loadMigrationsFromDirectory("../../migrations")
	if err != nil {
		log.Fatalf("Failed to load migrations: %v", err)
	}

	// Create migrator
	migrator := migration.NewMigrator(db)

	// Execute command
	switch command {
	case "migrate", "up":
		if err := migrator.Migrate(ctx, migrations); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		fmt.Println("All migrations completed successfully!")

	case "status":
		if err := migrator.Status(ctx, migrations); err != nil {
			log.Fatalf("Failed to get migration status: %v", err)
		}

	default:
		fmt.Printf("Usage: %s [migrate|up|status]\n", os.Args[0])
		fmt.Println("Commands:")
		fmt.Println("  migrate, up  - Run all pending migrations")
		fmt.Println("  status       - Show migration status")
		os.Exit(1)
	}
}

// maskDatabaseURL masks sensitive information in database URL for logging
func maskDatabaseURL(url string) string {
	// Simple masking - in production you might want more sophisticated masking
	if len(url) > 20 {
		return url[:10] + "***" + url[len(url)-7:]
	}
	return "***"
}