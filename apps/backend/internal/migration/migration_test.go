package migration

import (
	"testing"
	"testing/fstest"
)

// TestMigrationStructure validates the Migration struct
func TestMigrationStructure(t *testing.T) {
	migration := Migration{
		Version: 1,
		Name:    "initial_schema",
		SQL:     "CREATE TABLE test (id INTEGER);",
	}
	
	if migration.Version != 1 {
		t.Errorf("Expected Version to be 1, got %d", migration.Version)
	}
	
	if migration.Name != "initial_schema" {
		t.Errorf("Expected Name to be 'initial_schema', got %s", migration.Name)
	}
	
	if migration.SQL != "CREATE TABLE test (id INTEGER);" {
		t.Errorf("Expected SQL to be 'CREATE TABLE test (id INTEGER);', got %s", migration.SQL)
	}
	
	t.Log("Migration structure is valid")
}

// TestParseMigrationFile tests parsing migration files from filesystem
func TestParseMigrationFile(t *testing.T) {
	// Create a test filesystem
	testFS := fstest.MapFS{
		"001_initial_schema.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE urls (id BIGINT PRIMARY KEY);"),
		},
		"002_add_analytics.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE url_analytics (url_id BIGINT);"),
		},
		"invalid_filename.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE invalid ();"),
		},
	}
	
	// Test valid migration file
	migration, err := parseMigrationFile(testFS, "001_initial_schema.sql")
	if err != nil {
		t.Fatalf("Failed to parse valid migration file: %v", err)
	}
	
	if migration.Version != 1 {
		t.Errorf("Expected version 1, got %d", migration.Version)
	}
	
	if migration.Name != "initial_schema" {
		t.Errorf("Expected name 'initial_schema', got %s", migration.Name)
	}
	
	if migration.SQL != "CREATE TABLE urls (id BIGINT PRIMARY KEY);" {
		t.Errorf("Expected SQL content, got %s", migration.SQL)
	}
	
	// Test another valid migration file
	migration2, err := parseMigrationFile(testFS, "002_add_analytics.sql")
	if err != nil {
		t.Fatalf("Failed to parse second migration file: %v", err)
	}
	
	if migration2.Version != 2 {
		t.Errorf("Expected version 2, got %d", migration2.Version)
	}
	
	if migration2.Name != "add_analytics" {
		t.Errorf("Expected name 'add_analytics', got %s", migration2.Name)
	}
	
	// Test invalid filename format
	_, err = parseMigrationFile(testFS, "invalid_filename.sql")
	if err == nil {
		t.Error("Expected error for invalid filename format")
	}
	
	t.Log("Migration file parsing tests passed")
}

// TestLoadMigrationsFromFS tests loading migrations from filesystem
func TestLoadMigrationsFromFS(t *testing.T) {
	// Create a test filesystem with multiple migration files
	testFS := fstest.MapFS{
		"001_initial_schema.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE urls (id BIGINT PRIMARY KEY);"),
		},
		"003_add_indexes.sql": &fstest.MapFile{
			Data: []byte("CREATE INDEX idx_urls_short_code ON urls(short_code);"),
		},
		"002_add_analytics.sql": &fstest.MapFile{
			Data: []byte("CREATE TABLE url_analytics (url_id BIGINT);"),
		},
		"README.md": &fstest.MapFile{
			Data: []byte("This is a readme file"),
		},
	}
	
	migrations, err := LoadMigrationsFromFS(testFS)
	if err != nil {
		t.Fatalf("Failed to load migrations: %v", err)
	}
	
	// Should have 3 migrations (README.md should be ignored)
	if len(migrations) != 3 {
		t.Errorf("Expected 3 migrations, got %d", len(migrations))
	}
	
	// Migrations should be sorted by version
	expectedVersions := []int{1, 2, 3}
	for i, migration := range migrations {
		if migration.Version != expectedVersions[i] {
			t.Errorf("Expected migration %d to have version %d, got %d", 
				i, expectedVersions[i], migration.Version)
		}
	}
	
	// Check specific migration content
	if migrations[0].Name != "initial_schema" {
		t.Errorf("Expected first migration name to be 'initial_schema', got %s", migrations[0].Name)
	}
	
	if migrations[1].Name != "add_analytics" {
		t.Errorf("Expected second migration name to be 'add_analytics', got %s", migrations[1].Name)
	}
	
	if migrations[2].Name != "add_indexes" {
		t.Errorf("Expected third migration name to be 'add_indexes', got %s", migrations[2].Name)
	}
	
	t.Log("Migration loading and sorting tests passed")
}

// TestMigratorStructure validates the Migrator struct
func TestMigratorStructure(t *testing.T) {
	// Test creating a migrator with nil database (for structure validation only)
	migrator := NewMigrator(nil)
	
	if migrator == nil {
		t.Error("Expected migrator to be created")
	}
	
	if migrator.db != nil {
		t.Error("Expected database to be nil in test")
	}
	
	t.Log("Migrator structure is valid")
}

// TestMigrationFilenameValidation tests various filename formats
func TestMigrationFilenameValidation(t *testing.T) {
	testCases := []struct {
		filename    string
		shouldError bool
		expectedVer int
		expectedName string
	}{
		{"001_initial_schema.sql", false, 1, "initial_schema"},
		{"002_add_analytics.sql", false, 2, "add_analytics"},
		{"010_complex_migration_name.sql", false, 10, "complex_migration_name"},
		{"999_final_migration.sql", false, 999, "final_migration"},
		{"invalid_filename.sql", true, 0, ""},
		{"001.sql", true, 0, ""},
		{"abc_test.sql", true, 0, ""},
		{"001_test", false, 1, "test"}, // Missing .sql extension but parseMigrationFile doesn't check extension
	}
	
	for _, tc := range testCases {
		t.Run(tc.filename, func(t *testing.T) {
			// Create a test filesystem with the filename
			testFS := fstest.MapFS{
				tc.filename: &fstest.MapFile{
					Data: []byte("CREATE TABLE test ();"),
				},
			}
			
			migration, err := parseMigrationFile(testFS, tc.filename)
			
			if tc.shouldError {
				if err == nil {
					t.Errorf("Expected error for filename %s, but got none", tc.filename)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for filename %s: %v", tc.filename, err)
				}
				
				if migration.Version != tc.expectedVer {
					t.Errorf("Expected version %d, got %d", tc.expectedVer, migration.Version)
				}
				
				if migration.Name != tc.expectedName {
					t.Errorf("Expected name %s, got %s", tc.expectedName, migration.Name)
				}
			}
		})
	}
	
	t.Log("Migration filename validation tests passed")
}