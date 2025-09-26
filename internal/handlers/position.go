package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ai-resol/cboost-position/internal/database"
	"github.com/ai-resol/cboost-position/internal/logger"
	"github.com/ai-resol/cboost-position/internal/models"
	"github.com/ai-resol/cboost-position/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// getStringOrDefault returns the string value if pointer is not nil, otherwise returns default value
func getStringOrDefault(strPtr *string, defaultValue string) string {
	if strPtr != nil {
		return *strPtr
	}
	return defaultValue
}

// CreatePositionRequest represents the request body for creating a position
type CreatePositionRequest struct {
	Title        string  `form:"title" binding:"required"`
	Location     string  `form:"location"`
	Company      string  `form:"company"`
	URL          string  `form:"url"`
	Status       string  `form:"status"`
	ContactName  string  `form:"contact_name"`
	ContactPhone string  `form:"contact_phone"`
	ContactEmail string  `form:"contact_email"`
	Description  *string `form:"description"`
	Notes        *string `form:"notes"`
	ClosingDate  string  `form:"closing_date"`
}

// UpdatePositionRequest represents the request body for updating a position
type UpdatePositionRequest struct {
	Title        *string `form:"title"`
	Location     *string `form:"location"`
	Company      *string `form:"company"`
	URL          *string `form:"url"`
	Status       *string `form:"status"`
	ContactName  *string `form:"contact_name"`
	ContactPhone *string `form:"contact_phone"`
	ContactEmail *string `form:"contact_email"`
	Description  *string `form:"description"`
	Notes        *string `form:"notes"`
	ClosingDate  *string `json:"closing_date"`
}

// CreatePosition creates a new position
// @Summary Create a new position
// @Description Create a new job position with the provided details and optional document uploads
// @Tags positions
// @Accept json,multipart/form-data
// @Produce json
// @Param title formData string true "Position title"
// @Param location formData string false "Position location"
// @Param company formData string false "Company name"
// @Param url formData string false "Position URL"
// @Param status formData string false "Position status"
// @Param contact_name formData string false "Contact name"
// @Param contact_phone formData string false "Contact phone"
// @Param contact_email formData string false "Contact email"
// @Param description formData string false "Position description"
// @Param closing_date formData string false "Closing date (YYYY-MM-DD)"
// @Param documents formData file false "Document files to upload (multiple files supported)"
// @Param document_descriptions formData string false "Descriptions for uploaded documents (multiple values supported, one per document)"
// @Param body body CreatePositionRequest false "Position data (for JSON requests)"
// @Success 201 {object} models.PositionResponse "Position created successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body or status"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /positions [post]
func CreatePosition(c *gin.Context) {
	var req CreatePositionRequest
	if err := c.ShouldBind(&req); err != nil {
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
		Description:  getStringOrDefault(req.Description, ""),
		Notes:        getStringOrDefault(req.Notes, ""),
		ClosingDate:  utils.ParseDate(req.ClosingDate),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	logger.Infof("Closing date: %v", req.ClosingDate)

	db := database.GetDB()
	if err := db.Create(&position).Error; err != nil {
		logger.Errorf("Failed to create position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create position"})
		return
	}

	// Handle document uploads if any
	form, err := c.MultipartForm()
	if err == nil && form != nil {
		files := form.File["documents"]
		descriptions := form.Value["document_descriptions"]

		if len(files) > 0 {
			// Create upload directory
			uploadDir := fmt.Sprintf("uploads/positions/%s", position.ID)
			if err := os.MkdirAll(uploadDir, 0755); err != nil {
				logger.Errorf("Failed to create upload directory: %v", err)
				// Don't fail the position creation, just log the error
			} else {
				// Process each uploaded file
				for i, file := range files {
					// Validate file size (10MB limit)
					const maxFileSize = 10 << 20 // 10MB
					if file.Size > maxFileSize {
						logger.Warnf("File too large: %s (%d bytes)", file.Filename, file.Size)
						continue
					}

					// Validate file extension
					ext := strings.ToLower(filepath.Ext(file.Filename))
					allowedExtensions := map[string]bool{
						".pdf":  true,
						".doc":  true,
						".docx": true,
						".txt":  true,
						".rtf":  true,
						".png":  true,
						".jpg":  true,
						".jpeg": true,
					}
					if !allowedExtensions[ext] {
						logger.Warnf("Invalid file extension: %s for file %s", ext, file.Filename)
						continue
					}

					// Generate unique filename
					documentID := uuid.New().String()
					filename := fmt.Sprintf("%s_%s", documentID, file.Filename)
					filePath := filepath.Join(uploadDir, filename)

					// Save file to disk
					if err := c.SaveUploadedFile(file, filePath); err != nil {
						logger.Errorf("Failed to save file %s: %v", file.Filename, err)
						continue
					}

					// Get description for this document
					var description string
					if i < len(descriptions) && descriptions[i] != "" {
						description = descriptions[i]
					} else {
						description = file.Filename // fallback to filename if no description provided
					}

					// Create document record in database
					document := models.Document{
						ID:          documentID,
						PositionID:  position.ID,
						Description: description,
						Path:        filePath,
						URL:         fmt.Sprintf("/uploads/positions/%s/%s", position.ID, filename),
						CreatedAt:   time.Now(),
						UpdatedAt:   time.Now(),
					}

					if err := db.Create(&document).Error; err != nil {
						// If database save fails, clean up the uploaded file
						os.Remove(filePath)
						logger.Errorf("Failed to save document to database: %v", err)
						continue
					}

					logger.Infof("Document uploaded successfully: %s (%s) for position %s", documentID, description, position.ID)
				}
			}
		}
	}

	logger.Infof("Position created successfully: %s", position.ID)
	c.JSON(http.StatusCreated, position.ToDetailedResponse())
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
// @Router /positions/{id} [get]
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
	c.JSON(http.StatusOK, position.ToDetailedResponse())
}

// GetPositions retrieves a list of positions with pagination
// @Summary Get all positions
// @Description Retrieve a paginated list of positions with optional filtering
// @Tags positions
// @Accept json
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Items per page (default: 20, max: 100)"
// @Param status query string false "Filter by status"
// @Param company query string false "Filter by company name (partial match)"
// @Param location query string false "Filter by location (partial match)"
// @Success 200 {object} map[string]interface{} "Positions retrieved successfully"
// @Failure 400 {object} map[string]interface{} "Invalid status filter"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /positions [get]
func GetPositions(c *gin.Context) {
	// Parse pagination parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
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
	var positions []models.Position // need the table
	queryFields := utils.GetModelFields(&models.PositionBasicResponse{})
	selectString := strings.Join(queryFields, ", ")
	if err := query.Select(selectString).Offset(offset).Limit(limit).Order("created_at DESC").Find(&positions).Error; err != nil {
		logger.Errorf("Failed to retrieve positions: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve positions"})
		return
	}

	// Convert to response format
	positionResponses := make([]*models.PositionBasicResponse, len(positions))
	for i, position := range positions {
		positionResponses[i] = position.ToBasicResponse()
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
// @Success 200 {object} models.PositionDetailedResponse "Position updated successfully"
// @Failure 400 {object} map[string]interface{} "Invalid request body, ID, or status"
// @Failure 404 {object} map[string]interface{} "Position not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /positions/{id} [put]
func UpdatePosition(c *gin.Context) {
	id := c.Param("id")

	if id == "" {
		logger.Error("Position ID is required")
		c.JSON(http.StatusBadRequest, gin.H{"error": "Position ID is required"})
		return
	}

	var req UpdatePositionRequest
	if err := c.ShouldBind(&req); err != nil {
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
	if req.Description != nil {
		updates["description"] = *req.Description
	}

	if req.Notes != nil {
		updates["notes"] = *req.Notes
	}
	if req.ClosingDate != nil {
		updates["closing_date"] = *req.ClosingDate
	}
	updates["updated_at"] = time.Now()

	logger.Debugf("Updating position %s with data: %v", position.ID, updates)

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
	c.JSON(http.StatusOK, position.ToDetailedResponse())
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
