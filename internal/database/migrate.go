package database

import (
	"math/rand"

	"github.com/ai-resol/cboost-position/internal/logger"
	"github.com/ai-resol/cboost-position/internal/models"
	"github.com/brianvoe/gofakeit/v7"
)

// Migrate runs database migrations
func Migrate() error {
	logger.Info("Running database migrations...")

	// Auto-migrate the schema
	err := DB.AutoMigrate(
		&models.Position{}, &models.Document{},
	)

	if err != nil {
		logger.Errorf("Failed to auto-migrate database schema: %v", err)
		return err
	}

	logger.Info("Successfully migrated database schema")
	return nil
}

// SeedData creates initial data for development
func SeedData() error {
	logger.Info("Seeding initial data...")

	// Check if data already exists
	var count int64
	DB.Model(&models.Position{}).Count(&count)
	if count > 0 {
		logger.Info("Data already exists, seeding skipped")
		return nil
	}

	// Create sample Position for development
	gofakeit.Seed(0)
	positions := make([]models.Position, 5)

	statuses := models.GetValidStatuses()

	for i := 0; i < 5; i++ {
		// Randomly select a status
		randomStatus := statuses[rand.Intn(len(statuses))]

		positions[i] = models.Position{
			Title:        gofakeit.JobTitle(),
			Location:     gofakeit.City(),
			Company:      gofakeit.Company(),
			URL:          gofakeit.URL(),
			Status:       randomStatus,
			ContactName:  gofakeit.Name(),
			ContactPhone: gofakeit.Phone(),
			ContactEmail: gofakeit.Email(),
		}
	}

	// Save positions to database
	for _, position := range positions {
		if err := DB.Create(&position).Error; err != nil {
			logger.Errorf("Failed to create position: %v", err)
			return err
		}
	}

	logger.Infof("Successfully seeded %d positions", len(positions))
	return nil
}

// DropTables drops all tables in the database (use with caution)
func DropTables() error {
	logger.Info("Dropping all tables in the database...")
	if err := DB.Migrator().DropTable(&models.Position{}, &models.Document{}); err != nil {
		logger.Errorf("Failed to drop tables: %v", err)
		return err
	}
	logger.Info("Successfully dropped all tables")
	return nil
}
