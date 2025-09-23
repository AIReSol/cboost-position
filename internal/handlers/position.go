package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/ai-resol/cboost-position/internal/database"
	"github.com/ai-resol/cboost-position/internal/logger"
	"github.com/ai-resol/cboost-position/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// CreatePositionRequest represents the request body for creating a position
type CreatePositionRequest struct {
	Title        string `json:"title" binding:"required"`
	Location     string `json:"location"`
	Company      string `json:"company"`
	URL          string `json:"url"`
	Status       string `json:"status"`
	ContactName  string `json:"contact_name"`
	ContactPhone string `json:"contact_phone"`
	ContactEmail string `json:"contact_email"`
}

// UpdatePositionRequest represents the request body for updating a position
type UpdatePositionRequest struct {
	Title        *string `json:"title"`
	Location     *string `json:"location"`
	Company      *string `json:"company"`
	URL          *string `json:"url"`
	Status       *string `json:"status"`
	ContactName  *string `json:"contact_name"`
	ContactPhone *string `json:"contact_phone"`
	ContactEmail *string `json:"contact_email"`
}

// CreatePosition creates a new position
// @Summary Create a new position
// @Description Create a new job position with the provided details
// @Tags positions
// @Accept json
// @Produce json
// @Param position body CreatePositionRequest true "Position data"
// @Success 201 {object} models.PositionResponse "Position created successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body or status"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/positions [post]
func CreatePosition(c *gin.Context) {
	var req CreatePositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Errorf("Invalid request body: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Validate status if provided
	if req.Status != "" && !models.IsValidStatus(req.Status) {
		logger.Errorf("Invalid status: %s", req.Status)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status", "valid_statuses": models.GetValidStatuses()})
		return
	}

	// Set default status if not provided
	if req.Status == "" {
		req.Status = string(models.ProjectStatusOpen)
	}

	// Create position
	position := models.Position{
		ID:           uuid.New().String(),
		Title:        req.Title,
		Location:     req.Location,
		Company:      req.Company,
		URL:          req.URL,
		Status:       models.PositionStatus(req.Status),
		ContactName:  req.ContactName,
		ContactPhone: req.ContactPhone,
		ContactEmail: req.ContactEmail,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	db := database.GetDB()
	if err := db.Create(&position).Error; err != nil {
		logger.Errorf("Failed to create position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create position"})
		return
	}

	logger.Infof("Position created successfully: %s", position.ID)
	c.JSON(http.StatusCreated, position.ToResponse())
}

// GetPosition retrieves a single position by ID
// @Summary Get a position by ID
// @Description Retrieve a specific position by its ID, including associated documents
// @Tags positions
// @Accept json
// @Produce json
// @Param id path string true "Position ID"
// @Success 200 {object} models.PositionResponse "Position retrieved successfully"
// @Failure 400 {object} map[string]interface{} "Position ID is required"
// @Failure 404 {object} map[string]interface{} "Position not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/positions/{id} [get]
func GetPosition(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		logger.Error("Position ID is required")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Position ID is required"})
		return
	}

	db := database.GetDB()
	var position models.Position
	
	// Preload documents to include them in the response
	if err := db.Preload("Documents").First(&position, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Errorf("Position not found: %s", id)
			c.JSON(http.StatusNotFound, gin.H{"error": "Position not found"})
			return
		}
		logger.Errorf("Failed to retrieve position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve position"})
		return
	}

	logger.Infof("Position retrieved successfully: %s", position.ID)
	c.JSON(http.StatusOK, position.ToResponse())
}

// GetPositions retrieves a list of positions with pagination
// @Summary Get all positions
// @Description Retrieve a paginated list of positions with optional filtering
// @Tags positions
// @Accept json
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Items per page (default: 10, max: 100)"
// @Param status query string false "Filter by status"
// @Param company query string false "Filter by company name (partial match)"
// @Param location query string false "Filter by location (partial match)"
// @Success 200 {object} map[string]interface{} "Positions retrieved successfully"
// @Failure 400 {object} map[string]interface{} "Invalid status filter"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/positions [get]
func GetPositions(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	
	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	// Parse filter parameters
	status := c.Query("status")
	company := c.Query("company")
	location := c.Query("location")

	db := database.GetDB()
	query := db.Model(&models.Position{}).Preload("Documents")

	// Apply filters
	if status != "" {
		if !models.IsValidStatus(status) {
			logger.Errorf("Invalid status filter: %s", status)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status", "valid_statuses": models.GetValidStatuses()})
			return
		}
		query = query.Where("status = ?", status)
	}
	if company != "" {
		query = query.Where("company ILIKE ?", "%"+company+"%")
	}
	if location != "" {
		query = query.Where("location ILIKE ?", "%"+location+"%")
	}

	// Get total count for pagination
	var total int64
	if err := query.Count(&total).Error; err != nil {
		logger.Errorf("Failed to count positions: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count positions"})
		return
	}

	// Get positions with pagination
	var positions []models.Position
	if err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&positions).Error; err != nil {
		logger.Errorf("Failed to retrieve positions: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve positions"})
		return
	}

	// Convert to response format
	positionResponses := make([]*models.PositionResponse, len(positions))
	for i, position := range positions {
		positionResponses[i] = position.ToResponse()
	}

	// Calculate pagination metadata
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	hasNext := page < totalPages
	hasPrev := page > 1

	response := gin.H{
		"data": positionResponses,
		"pagination": gin.H{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": totalPages,
			"has_next":    hasNext,
			"has_prev":    hasPrev,
		},
	}

	logger.Infof("Retrieved %d positions (page %d, limit %d)", len(positions), page, limit)
	c.JSON(http.StatusOK, response)
}

// UpdatePosition updates an existing position
// @Summary Update a position
// @Description Update an existing position with the provided data (partial updates supported)
// @Tags positions
// @Accept json
// @Produce json
// @Param id path string true "Position ID"
// @Param position body UpdatePositionRequest true "Position update data"
// @Success 200 {object} models.PositionResponse "Position updated successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body, ID, or status"
// @Failure 404 {object} map[string]interface{} "Position not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/positions/{id} [put]
func UpdatePosition(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		logger.Error("Position ID is required")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Position ID is required"})
		return
	}

	var req UpdatePositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Errorf("Invalid request body: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body", "details": err.Error()})
		return
	}

	// Validate status if provided
	if req.Status != nil && !models.IsValidStatus(*req.Status) {
		logger.Errorf("Invalid status: %s", *req.Status)
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status", "valid_statuses": models.GetValidStatuses()})
		return
	}

	db := database.GetDB()
	var position models.Position

	// Check if position exists
	if err := db.First(&position, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Errorf("Position not found: %s", id)
			c.JSON(http.StatusNotFound, gin.H{"error": "Position not found"})
			return
		}
		logger.Errorf("Failed to retrieve position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve position"})
		return
	}

	// Update fields if provided
	updates := make(map[string]interface{})
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Location != nil {
		updates["location"] = *req.Location
	}
	if req.Company != nil {
		updates["company"] = *req.Company
	}
	if req.URL != nil {
		updates["url"] = *req.URL
	}
	if req.Status != nil {
		updates["status"] = *req.Status
	}
	if req.ContactName != nil {
		updates["contact_name"] = *req.ContactName
	}
	if req.ContactPhone != nil {
		updates["contact_phone"] = *req.ContactPhone
	}
	if req.ContactEmail != nil {
		updates["contact_email"] = *req.ContactEmail
	}
	updates["updated_at"] = time.Now()

	// Perform update
	if err := db.Model(&position).Updates(updates).Error; err != nil {
		logger.Errorf("Failed to update position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update position"})
		return
	}

	// Reload position with documents
	if err := db.Preload("Documents").First(&position, "id = ?", id).Error; err != nil {
		logger.Errorf("Failed to reload position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to reload position"})
		return
	}

	logger.Infof("Position updated successfully: %s", position.ID)
	c.JSON(http.StatusOK, position.ToResponse())
}

// DeletePosition deletes a position by ID
// @Summary Delete a position
// @Description Delete a position and all its associated documents
// @Tags positions
// @Accept json
// @Produce json
// @Param id path string true "Position ID"
// @Success 200 {object} map[string]interface{} "Position deleted successfully"
// @Failure 400 {object} map[string]interface{} "Position ID is required"
// @Failure 404 {object} map[string]interface{} "Position not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /api/v1/positions/{id} [delete]
func DeletePosition(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		logger.Error("Position ID is required")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Position ID is required"})
		return
	}

	db := database.GetDB()
	var position models.Position

	// Check if position exists
	if err := db.First(&position, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Errorf("Position not found: %s", id)
			c.JSON(http.StatusNotFound, gin.H{"error": "Position not found"})
			return
		}
		logger.Errorf("Failed to retrieve position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve position"})
		return
	}

	// Delete associated documents first (cascade delete)
	if err := db.Where("position_id = ?", id).Delete(&models.Document{}).Error; err != nil {
		logger.Errorf("Failed to delete associated documents: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete associated documents"})
		return
	}

	// Delete the position
	if err := db.Delete(&position).Error; err != nil {
		logger.Errorf("Failed to delete position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete position"})
		return
	}

	logger.Infof("Position deleted successfully: %s", id)
	c.JSON(http.StatusOK, gin.H{"message": "Position deleted successfully"})
}