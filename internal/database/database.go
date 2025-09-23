package database

import (
	"fmt"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/ai-resol/cboost-position/internal/logger"
)

// DB holds the database connection
var DB *gorm.DB

// GetDB returns the database connection
func GetDB() *gorm.DB {
	return DB
}

// Connect establishes database connection
func Connect() {
	logger.Info("Attempting to connect to database...")

	config := GetDBConfig()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode,
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Info),
	})

	if err != nil {
		logger.Errorf("Failed to connect to database: %v", err)
		// panic("failed to connect database")
	}

	logger.Info("Successfully connected to database")
}

// Close
func Close() error {
	sqlDB, err := DB.DB()
	if err != nil {
		logger.Errorf("Failed to get database connection: %v", err)
		return err
	}

	return sqlDB.Close()
}
