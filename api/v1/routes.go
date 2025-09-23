package v1

import (
	"github.com/ai-resol/cboost-position/internal/handlers"
	"github.com/ai-resol/cboost-position/internal/middleware"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRoutes configures all API routes
func SetupRoutes(r *gin.Engine) {
	// Initialize handlers
	healthHandler := handlers.NewHealthHandler()
	generalHandler := handlers.NewGeneralHandler()

	// Add CORS middleware
	r.Use(middleware.CORSMiddleware())

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Root endpoint
	r.GET("/", generalHandler.ServiceInfo)

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		// general and health routes
		v1.GET("/", generalHandler.ServiceInfo)
		v1.GET("/health", healthHandler.HealthCheck)

		// Position routes
		positions := v1.Group("/positions")
		{
			positions.GET("/", handlers.GetPositions)
			positions.POST("/", handlers.CreatePosition)
			positions.GET("/:id", handlers.GetPosition)
			positions.PUT("/:id", handlers.UpdatePosition)
			positions.DELETE("/:id", handlers.DeletePosition)

			// Document routes for positions
			documents := positions.Group("/:id/documents")
			{
				documents.POST("/", handlers.UploadDocument)
				documents.GET("/", handlers.GetDocuments)
				documents.DELETE("/:document_id", handlers.DeleteDocument)
				documents.GET("/:document_id/download", handlers.DownloadDocument)
			}
		}
	}
}
