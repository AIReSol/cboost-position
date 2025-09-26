package main

import (
	"math/rand"
	"os"

	"github.com/ai-resol/cboost-position/internal/database"
	"github.com/ai-resol/cboost-position/internal/logger"
	"github.com/ai-resol/cboost-position/internal/models"
	"github.com/brianvoe/gofakeit/v7"
	"github.com/joho/godotenv"
)

func main() {
	// load environment variables
	if err := godotenv.Load(); err != nil {
		logger.Fatalf("Error loading .env file: %v", err)
	}

	// Connect to database
	database.Connect()
	db := database.GetDB()

	// Check if positions table is empty
	var count int64
	var n_positions = 100
	db.Model(&models.Position{}).Count(&count)
	if int(count) >= n_positions {
		logger.Info("Data already exists, seeding skipped")
		os.Exit(0)
	}

	// Create sample Position for development
	gofakeit.Seed(0)
	n_new_positions := n_positions - int(count)
	positions := make([]models.Position, n_new_positions)

	statuses := models.GetValidStatuses()

	for i := 0; i < n_new_positions; i++ {
		// Randomly select a status
		randomStatus := statuses[rand.Intn(len(statuses))]

		positions[i] = models.Position{
			ID:           gofakeit.UUID(),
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
		if err := db.Create(&position).Error; err != nil {
			logger.Errorf("Failed to create position: %v", err)

			// Delete all positions from database on error
			if err := db.Where("1 = 1").Delete(&models.Position{}).Error; err != nil {
				logger.Errorf("Failed to delete positions: %v", err)
				os.Exit(1)
			}

			os.Exit(1)
		}
	}

	logger.Infof("Successfully seeded %d positions", len(positions))
}
