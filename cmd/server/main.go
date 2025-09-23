// @title Job Application Management API
// @version 1.0
// @description A simple REST API for managing job applications
// @termsOfService http://swagger.io/terms/

// @contact.name AIRS
// @contact.url https:mlresol.com/contact
// @contact.email mlresolx@gmail.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1
// @schemes http
package main

import (
	"os"

	v1 "github.com/ai-resol/cboost-position/api/v1"
	_ "github.com/ai-resol/cboost-position/docs"
	"github.com/ai-resol/cboost-position/internal/database"
	"github.com/ai-resol/cboost-position/internal/logger"
	"github.com/ai-resol/cboost-position/internal/metrics"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// load environment variable
	if err := godotenv.Load(); err != nil {
		logger.Fatalf("Error loading .env file: %v", err)
	}

	// initialize logger
	logger.Init()

	// initialize database connection
	database.Connect()

	// initialize metrics
	metrics.Init()

	// Create Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Serve static files for uploads
	r.Static("/uploads", "./uploads")

	// Setup all routes
	v1.SetupRoutes(r)

	// get port from environment variable
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Start server on port
	logger.Info("Server is running on port " + port)
	r.Run(":" + port)
}
