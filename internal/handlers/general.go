package handlers

import (
	"net/http"

	"github.com/ai-resol/cboost-position/internal/models"
	"github.com/gin-gonic/gin"
)

// GeneralHandler handles general endpoints
type GeneralHandler struct{}

// NewGeneralHandler creates a new general handler
func NewGeneralHandler() *GeneralHandler {
	return &GeneralHandler{}
}

// ServiceInfo handles GET / endpoint
// @Summary Get service information
// @Description Returns basic service information
// @Tags general
// @Accept json
// @Produce json
// @Success 200 {object} models.ServiceInfo
// @Router / [get]
func (g *GeneralHandler) ServiceInfo(c *gin.Context) {
	response := models.ServiceInfo{
		Service: "Job Application Management API",
		Version: "0.0.1",
		Status:  "running",
	}
	c.JSON(http.StatusOK, response)
}
