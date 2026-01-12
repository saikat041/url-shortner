package migration

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Migration represents a single database migration
type Migration struct {
	Version int
	Name    string
	SQL     string
}

// Migrator handles database migrations
type Migrator struct {
	db *pgxpool.Pool
}

// NewMigrator creates a new migrator instance
func NewMigrator(db *pgxpool.Pool) *Migrator {
	return &Migrator{db: db}
}

// createMigrationsTable creates the migrations tracking table if it doesn't exist
func (m *Migrator) createMigrationsTable(ctx context.Context) error {
	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			applied_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
		);
	`
	_, err := m.db.Exec(ctx, query)
	return err
}

// getAppliedMigrations returns a set of applied migration versions
func (m *Migrator) getAppliedMigrations(ctx context.Context) (map[int]bool, error) {
	applied := make(map[int]bool)
	
	rows, err := m.db.Query(ctx, "SELECT version FROM schema_migrations")
	if err != nil {
		return nil, fmt.Errorf("failed to query applied migrations: %w", err)
	}
	defer rows.Close()
	
	for rows.Next() {
		var version int
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("failed to scan migration version: %w", err)
		}
		applied[version] = true
	}
	
	return applied, rows.Err()
}

// recordMigration records a migration as applied
func (m *Migrator) recordMigration(ctx context.Context, migration Migration) error {
	query := `
		INSERT INTO schema_migrations (version, name, applied_at)
		VALUES ($1, $2, $3)
	`
	_, err := m.db.Exec(ctx, query, migration.Version, migration.Name, time.Now())
	return err
}

// LoadMigrationsFromDirectory loads migrations from a directory on disk
func LoadMigrationsFromDirectory(dir string) ([]Migration, error) {
	var migrations []Migration
	
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		
		if info.IsDir() || !strings.HasSuffix(path, ".sql") {
			return nil
		}
		
		migration, err := parseMigrationFileFromDisk(path)
		if err != nil {
			return fmt.Errorf("failed to parse migration file %s: %w", path, err)
		}
		
		migrations = append(migrations, migration)
		return nil
	})
	
	if err != nil {
		return nil, err
	}
	
	// Sort migrations by version
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})
	
	return migrations, nil
}

// parseMigrationFileFromDisk parses a migration file from disk
func parseMigrationFileFromDisk(path string) (Migration, error) {
	filename := filepath.Base(path)
	
	// Parse version from filename (e.g., "001_initial_schema.sql" -> version 1)
	parts := strings.SplitN(filename, "_", 2)
	if len(parts) != 2 {
		return Migration{}, fmt.Errorf("invalid migration filename format: %s", filename)
	}
	
	version, err := strconv.Atoi(parts[0])
	if err != nil {
		return Migration{}, fmt.Errorf("invalid version number in filename %s: %w", filename, err)
	}
	
	// Extract name (remove .sql extension)
	name := strings.TrimSuffix(parts[1], ".sql")
	
	// Read SQL content
	content, err := os.ReadFile(path)
	if err != nil {
		return Migration{}, fmt.Errorf("failed to read migration file %s: %w", path, err)
	}
	
	return Migration{
		Version: version,
		Name:    name,
		SQL:     string(content),
	}, nil
}

// LoadMigrationsFromFS loads migrations from an embedded filesystem
func LoadMigrationsFromFS(migrationFS fs.FS) ([]Migration, error) {
	var migrations []Migration
	
	err := fs.WalkDir(migrationFS, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		
		if d.IsDir() || !strings.HasSuffix(path, ".sql") {
			return nil
		}
		
		migration, err := parseMigrationFile(migrationFS, path)
		if err != nil {
			return fmt.Errorf("failed to parse migration file %s: %w", path, err)
		}
		
		migrations = append(migrations, migration)
		return nil
	})
	
	if err != nil {
		return nil, err
	}
	
	// Sort migrations by version
	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].Version < migrations[j].Version
	})
	
	return migrations, nil
}

// parseMigrationFile parses a migration file and extracts version, name, and SQL
func parseMigrationFile(migrationFS fs.FS, path string) (Migration, error) {
	filename := filepath.Base(path)
	
	// Parse version from filename (e.g., "001_initial_schema.sql" -> version 1)
	parts := strings.SplitN(filename, "_", 2)
	if len(parts) != 2 {
		return Migration{}, fmt.Errorf("invalid migration filename format: %s", filename)
	}
	
	version, err := strconv.Atoi(parts[0])
	if err != nil {
		return Migration{}, fmt.Errorf("invalid version number in filename %s: %w", filename, err)
	}
	
	// Extract name (remove .sql extension)
	name := strings.TrimSuffix(parts[1], ".sql")
	
	// Read SQL content
	content, err := fs.ReadFile(migrationFS, path)
	if err != nil {
		return Migration{}, fmt.Errorf("failed to read migration file %s: %w", path, err)
	}
	
	return Migration{
		Version: version,
		Name:    name,
		SQL:     string(content),
	}, nil
}

// Migrate runs all pending migrations
func (m *Migrator) Migrate(ctx context.Context, migrations []Migration) error {
	// Create migrations table if it doesn't exist
	if err := m.createMigrationsTable(ctx); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}
	
	// Get applied migrations
	applied, err := m.getAppliedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}
	
	// Run pending migrations
	for _, migration := range migrations {
		if applied[migration.Version] {
			fmt.Printf("Migration %03d_%s already applied, skipping\n", migration.Version, migration.Name)
			continue
		}
		
		fmt.Printf("Applying migration %03d_%s...\n", migration.Version, migration.Name)
		
		// Execute migration in a transaction
		tx, err := m.db.Begin(ctx)
		if err != nil {
			return fmt.Errorf("failed to begin transaction for migration %d: %w", migration.Version, err)
		}
		
		// Execute the migration SQL
		if _, err := tx.Exec(ctx, migration.SQL); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("failed to execute migration %d: %w", migration.Version, err)
		}
		
		// Record the migration
		if _, err := tx.Exec(ctx, 
			"INSERT INTO schema_migrations (version, name, applied_at) VALUES ($1, $2, $3)",
			migration.Version, migration.Name, time.Now()); err != nil {
			tx.Rollback(ctx)
			return fmt.Errorf("failed to record migration %d: %w", migration.Version, err)
		}
		
		// Commit the transaction
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("failed to commit migration %d: %w", migration.Version, err)
		}
		
		fmt.Printf("Migration %03d_%s applied successfully\n", migration.Version, migration.Name)
	}
	
	return nil
}

// Status returns the current migration status
func (m *Migrator) Status(ctx context.Context, migrations []Migration) error {
	// Create migrations table if it doesn't exist
	if err := m.createMigrationsTable(ctx); err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}
	
	// Get applied migrations
	applied, err := m.getAppliedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("failed to get applied migrations: %w", err)
	}
	
	fmt.Println("Migration Status:")
	fmt.Println("================")
	
	for _, migration := range migrations {
		status := "PENDING"
		if applied[migration.Version] {
			status = "APPLIED"
		}
		fmt.Printf("%03d_%s: %s\n", migration.Version, migration.Name, status)
	}
	
	return nil
}