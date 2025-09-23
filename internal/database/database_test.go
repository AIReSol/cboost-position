package database

import (
	"os"
	"testing"

	"github.com/ai-resol/cboost-position/internal/logger"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	// Initialize logger for tests
	logger.Init()

	// Run tests
	code := m.Run()

	// Cleanup
	if DB != nil {
		Close()
	}

	os.Exit(code)
}

func TestConnect_Success(t *testing.T) {
	// load environment variable from project root
	if err := godotenv.Load("../../.env"); err != nil {
		logger.Fatalf("Error loading .env file: %v", err)
	}

	// // Set up test environment variables
	// os.Setenv("DB_HOST", "localhost")
	// os.Setenv("DB_PORT", "5432")
	// os.Setenv("DB_USER", "test_user")
	// os.Setenv("DB_PASSWORD", "test_password")
	// os.Setenv("DB_NAME", "test_db")
	// os.Setenv("DB_SSLMODE", "disable")

	// Mock successful connection (this would require a test database)
	// For unit testing, you might want to use a mock or test container

	// Test that Connect doesn't panic with valid config
	assert.NotPanics(t, func() {
		Connect()
	})

	// Clean up environment variables
	// os.Unsetenv("DB_HOST")
	// os.Unsetenv("DB_PORT")
	// os.Unsetenv("DB_USER")
	// os.Unsetenv("DB_PASSWORD")
	// os.Unsetenv("DB_NAME")
	// os.Unsetenv("DB_SSLMODE")
}

/*
func TestConnect_InvalidConfig(t *testing.T) {
	// Set up invalid environment variables
	os.Setenv("DB_HOST", "invalid_host")
	os.Setenv("DB_PORT", "invalid_port")
	os.Setenv("DB_USER", "")
	os.Setenv("DB_PASSWORD", "")
	os.Setenv("DB_NAME", "")
	os.Setenv("DB_SSLMODE", "disable")

	// Test that Connect handles invalid config gracefully
	assert.NotPanics(t, func() {
		Connect()
	})

	// DB should be nil or connection should fail
	if DB != nil {
		sqlDB, err := DB.DB()
		if err == nil {
			err = sqlDB.Ping()
			assert.Error(t, err, "Expected connection to fail with invalid config")
		}
	}

	// Clean up environment variables
	os.Unsetenv("DB_HOST")
	os.Unsetenv("DB_PORT")
	os.Unsetenv("DB_USER")
	os.Unsetenv("DB_PASSWORD")
	os.Unsetenv("DB_NAME")
	os.Unsetenv("DB_SSLMODE")
}

func TestGetDB(t *testing.T) {
	// Test GetDB returns the global DB instance
	originalDB := DB

	// Set a mock DB instance
	mockDB := &gorm.DB{}
	DB = mockDB

	result := GetDB()
	assert.Equal(t, mockDB, result, "GetDB should return the global DB instance")

	// Restore original DB
	DB = originalDB
}

func TestClose_Success(t *testing.T) {
	// Skip if no real database connection
	if DB == nil {
		t.Skip("No database connection available for testing")
	}

	// Test Close function
	err := Close()

	// Close should not return an error with valid connection
	assert.NoError(t, err, "Close should not return an error with valid connection")
}

func TestClose_NoConnection(t *testing.T) {
	// Save original DB
	originalDB := DB

	// Set DB to nil to simulate no connection
	DB = nil

	// Test Close with no connection - this should handle gracefully
	// Note: This test might panic depending on implementation
	// You may need to modify Close() to handle nil DB

	// Restore original DB
	DB = originalDB
}

// Integration test - requires actual database
func TestConnect_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// This test requires a real PostgreSQL database
	// You can run it with: go test -v ./internal/database
	// Make sure you have a test database running

	os.Setenv("DB_HOST", "localhost")
	os.Setenv("DB_PORT", "5432")
	os.Setenv("DB_USER", "postgres")
	os.Setenv("DB_PASSWORD", "password")
	os.Setenv("DB_NAME", "test_position_db")
	os.Setenv("DB_SSLMODE", "disable")

	// Attempt connection
	Connect()

	if DB != nil {
		// Test that we can ping the database
		sqlDB, err := DB.DB()
		if err == nil {
			err = sqlDB.Ping()
			assert.NoError(t, err, "Should be able to ping the database")
		}

		// Test that we can perform a simple query
		var version string
		err = DB.Raw("SELECT version()").Scan(&version).Error
		assert.NoError(t, err, "Should be able to execute a simple query")
		assert.NotEmpty(t, version, "Version should not be empty")
	}

	// Clean up
	os.Unsetenv("DB_HOST")
	os.Unsetenv("DB_PORT")
	os.Unsetenv("DB_USER")
	os.Unsetenv("DB_PASSWORD")
	os.Unsetenv("DB_NAME")
	os.Unsetenv("DB_SSLMODE")
}
*/
