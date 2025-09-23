package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/ai-resol/cboost-position/internal/logger"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		logger.Error("No .env file found")
	}

	// Parse command line flags
	var direction = flag.String("direction", "up", "Migration direction: up or down")
	var steps = flag.Int("steps", 0, "Number of migration steps (0 = all)")
	flag.Parse()

	// Get database connection details from environment
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbSSLMode := os.Getenv("DB_SSLMODE")

	// Check if all required environment variables are set
	if dbHost == "" || dbPort == "" || dbUser == "" || dbPassword == "" || dbName == "" {
		log.Fatal("Required database environment variables are missing (DB_HOST, DB_PORT, DB_USER, DB_PASSWORD, DB_NAME)")
	}

	// Set default SSL mode if not provided
	if dbSSLMode == "" {
		dbSSLMode = "disable"
	}

	// Construct database URL
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		dbUser, dbPassword, dbHost, dbPort, dbName, dbSSLMode)

	// Create migrate instance
	m, err := migrate.New(
		"file://migrations",
		dbURL,
	)
	if err != nil {
		log.Fatalf("Failed to create migrate instance: %v", err)
	}
	defer m.Close()

	// Get current version before migration
	currentVersion, dirty, err := m.Version()
	if err != nil && err != migrate.ErrNilVersion {
		log.Printf("Warning: Could not get current version: %v", err)
	}

	if err != migrate.ErrNilVersion {
		logger.Infof("Current migration version: %d (dirty: %t)\n", currentVersion, dirty)
	} else {
		logger.Info("No migrations have been applied yet")
	}

	// Execute migration based on direction and steps
	switch *direction {
	case "up":
		if *steps == 0 {
			logger.Info("Applying all pending migrations...")
			err = m.Up()
		} else {
			logger.Infof("Applying %d migration step(s) up...\n", *steps)
			err = m.Steps(*steps)
		}
	case "down":
		if *steps == 0 {
			logger.Info("Rolling back all migrations...")
			err = m.Down()
		} else {
			logger.Infof("Rolling back %d migration step(s)...\n", *steps)
			err = m.Steps(-*steps)
		}
	default:
		logger.Fatal("Invalid direction. Use 'up' or 'down'")
	}

	if err != nil {
		if err == migrate.ErrNoChange {
			logger.Info("No migrations to apply")
		} else {
			logger.Fatalf("Migration failed: %v", err)
		}
	} else {
		// Get new version after migration
		newVersion, newDirty, err := m.Version()
		if err != nil && err != migrate.ErrNilVersion {
			logger.Infof("Warning: Could not get new version: %v", err)
		}

		if err != migrate.ErrNilVersion {
			logger.Infof("Migration %s completed successfully\n", *direction)
			logger.Infof("New migration version: %d (dirty: %t)\n", newVersion, newDirty)
		} else {
			logger.Infof("Migration %s completed successfully - all migrations rolled back\n", *direction)
		}
	}
}
