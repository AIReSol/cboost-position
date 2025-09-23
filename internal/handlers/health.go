package handlers

import (
	"net/http"

	"github.com/ai-resol/cboost-position/internal/models"
	"github.com/gin-gonic/gin"
)

// HealthHandler handles health-related endpoints
type HealthHandler struct{}

// NewHealthHandler creates a new health handler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

// HealthCheck handles GET /health endpoint
// @Summary Health check
// @Description Returns the health status of the service
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} models.Response
// @Router /health [get]
func (h *HealthHandler) HealthCheck(c *gin.Context) {
	response := models.Response{
		Message: "Service is healthy and running",
		Status:  "ok",
	}
	c.JSON(http.StatusOK, response)
}
