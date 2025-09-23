package handlers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ai-resol/cboost-position/internal/database"
	"github.com/ai-resol/cboost-position/internal/logger"
	"github.com/ai-resol/cboost-position/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UploadDocumentRequest represents the request for uploading a document
type UploadDocumentRequest struct {
	Description string `form:"description"`
}

// Allowed file extensions and MIME types for security
var allowedExtensions = map[string]bool{
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".txt":  true,
	".rtf":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
}

var allowedMimeTypes = map[string]bool{
	"application/pdf":    true,
	"application/msword": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
	"text/plain":      true,
	"application/rtf": true,
	"image/png":       true,
	"image/jpeg":      true,
}

// UploadDocument handles POST /positions/:id/documents
// @Summary Upload a document for a position
// @Description Upload a document file (PDF, DOC, DOCX, TXT, RTF) for a specific position
// @Tags documents
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Position ID"
// @Param document formData file true "Document file to upload"
// @Param description formData string false "Description for the document"
// @Success 201 {object} models.DocumentResponse "Document uploaded successfully"
// @Failure 400 {object} map[string]interface{} "Invalid file, file too large, or unsupported file type"
// @Failure 404 {object} map[string]interface{} "Position not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /positions/{id}/documents [post]
func UploadDocument(c *gin.Context) {
	positionID := c.Param("id")

	// Validate position exists
	db := database.GetDB()
	var position models.Position
	if err := db.First(&position, "id = ?", positionID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Warnf("Position not found: %s", positionID)
			c.JSON(http.StatusNotFound, gin.H{"error": "Position not found"})
			return
		}
		logger.Errorf("Failed to query position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query position"})
		return
	}

	// Get uploaded file
	file, err := c.FormFile("document")
	if err != nil {
		logger.Errorf("Failed to get uploaded file: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded or invalid file"})
		return
	}

	// Validate file size (10MB limit)
	const maxFileSize = 10 << 20 // 10MB
	if file.Size > maxFileSize {
		logger.Warnf("File too large: %d bytes", file.Size)
		c.JSON(http.StatusBadRequest, gin.H{"error": "File size exceeds 10MB limit"})
		return
	}

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExtensions[ext] {
		logger.Warnf("Invalid file extension: %s", ext)
		c.JSON(http.StatusBadRequest, gin.H{"error": "File type not allowed. Allowed types: PDF, DOC, DOCX, TXT, RTF"})
		return
	}

	// Open and validate MIME type
	src, err := file.Open()
	if err != nil {
		logger.Errorf("Failed to open uploaded file: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process file"})
		return
	}
	defer src.Close()

	// Read first 512 bytes to detect MIME type
	buffer := make([]byte, 512)
	_, err = src.Read(buffer)
	if err != nil {
		logger.Errorf("Failed to read file for MIME detection: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process file"})
		return
	}

	mimeType := http.DetectContentType(buffer)
	if !allowedMimeTypes[mimeType] {
		logger.Warnf("Invalid MIME type: %s", mimeType)
		c.JSON(http.StatusBadRequest, gin.H{"error": "File type not allowed"})
		return
	}

	// Create upload directory
	uploadDir := fmt.Sprintf("uploads/positions/%s", positionID)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		logger.Errorf("Failed to create upload directory: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create upload directory"})
		return
	}

	// Generate unique filename to prevent conflicts
	documentID := uuid.New().String()
	filename := fmt.Sprintf("%s_%s", documentID, file.Filename)
	filePath := filepath.Join(uploadDir, filename)

	// Save file to disk
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		logger.Errorf("Failed to save file: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Get document name from form or use filename
	var req UploadDocumentRequest
	if err := c.ShouldBind(&req); err != nil {
		logger.Errorf("Failed to bind request: %v", err)
	}

	documentDescription := req.Description
	if documentDescription == "" {
		documentDescription = file.Filename
	}

	// Create document record in database
	document := models.Document{
		ID:          documentID,
		PositionID:  positionID,
		Description: documentDescription,
		Path:        filePath,
		URL:         fmt.Sprintf("/uploads/positions/%s/%s", positionID, filename),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := db.Create(&document).Error; err != nil {
		// If database save fails, clean up the uploaded file
		os.Remove(filePath)
		logger.Errorf("Failed to save document to database: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save document"})
		return
	}

	logger.Infof("Document uploaded successfully: %s for position %s", documentID, positionID)
	c.JSON(http.StatusCreated, gin.H{
		"message":  "Document uploaded successfully",
		"document": document,
	})
}

// DeleteDocument handles DELETE /positions/:id/documents/:document_id
// @Summary Delete a document
// @Description Delete a specific document from a position (removes both file and database record)
// @Tags documents
// @Accept json
// @Produce json
// @Param id path string true "Position ID"
// @Param document_id path string true "Document ID"
// @Success 200 {object} map[string]interface{} "Document deleted successfully"
// @Failure 404 {object} map[string]interface{} "Document not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /positions/{id}/documents/{document_id} [delete]
func DeleteDocument(c *gin.Context) {
	positionID := c.Param("id")
	documentID := c.Param("document_id")

	db := database.GetDB()

	// Find the document
	var document models.Document
	if err := db.First(&document, "id = ? AND position_id = ?", documentID, positionID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Warnf("Document not found: %s for position %s", documentID, positionID)
			c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
			return
		}
		logger.Errorf("Failed to query document: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query document"})
		return
	}

	// Delete file from disk
	if document.Path != "" {
		if err := os.Remove(document.Path); err != nil {
			// Log error but don't fail the request - database cleanup is more important
			logger.Warnf("Failed to delete file from disk: %v", err)
		}
	}

	// Delete document record from database
	if err := db.Delete(&document).Error; err != nil {
		logger.Errorf("Failed to delete document from database: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete document"})
		return
	}

	logger.Infof("Document deleted successfully: %s for position %s", documentID, positionID)
	c.JSON(http.StatusOK, gin.H{
		"message": "Document deleted successfully",
	})
}

// GetDocuments handles GET /positions/:id/documents
// @Summary Get all documents for a position
// @Description Retrieve all documents associated with a specific position
// @Tags documents
// @Accept json
// @Produce json
// @Param id path string true "Position ID"
// @Success 200 {object} map[string]interface{} "Documents retrieved successfully"
// @Failure 404 {object} map[string]interface{} "Position not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /positions/{id}/documents [get]
func GetDocuments(c *gin.Context) {
	positionID := c.Param("id")

	// Validate position exists
	db := database.GetDB()
	var position models.Position
	if err := db.First(&position, "id = ?", positionID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Warnf("Position not found: %s", positionID)
			c.JSON(http.StatusNotFound, gin.H{"error": "Position not found"})
			return
		}
		logger.Errorf("Failed to query position: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query position"})
		return
	}

	// Get all documents for the position
	var documents []models.Document
	if err := db.Where("position_id = ?", positionID).Order("created_at DESC").Find(&documents).Error; err != nil {
		logger.Errorf("Failed to query documents: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve documents"})
		return
	}

	// Convert to response format
	documentResponses := make([]models.DocumentResponse, len(documents))
	for i, doc := range documents {
		documentResponses[i] = models.DocumentResponse{
			ID:          doc.ID,
			Description: doc.Description,
			Path:        doc.Path,
			URL:         doc.URL,
			CreatedAt:   doc.CreatedAt,
			UpdatedAt:   doc.UpdatedAt,
		}
	}

	logger.Infof("Retrieved %d documents for position %s", len(documents), positionID)
	c.JSON(http.StatusOK, gin.H{
		"documents": documentResponses,
		"count":     len(documents),
	})
}

// DownloadDocument handles GET /positions/:id/documents/:document_id/download
// @Summary Download a document
// @Description Download a specific document file from a position
// @Tags documents
// @Accept json
// @Produce application/octet-stream
// @Param id path string true "Position ID"
// @Param document_id path string true "Document ID"
// @Success 200 {file} file "Document file"
// @Failure 404 {object} map[string]interface{} "Document or file not found"
// @Failure 500 {object} map[string]interface{} "Internal server error"
// @Router /positions/{id}/documents/{document_id}/download [get]
func DownloadDocument(c *gin.Context) {
	positionID := c.Param("id")
	documentID := c.Param("document_id")

	db := database.GetDB()

	// Find the document
	var document models.Document
	if err := db.First(&document, "id = ? AND position_id = ?", documentID, positionID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			logger.Warnf("Document not found: %s for position %s", documentID, positionID)
			c.JSON(http.StatusNotFound, gin.H{"error": "Document not found"})
			return
		}
		logger.Errorf("Failed to query document: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query document"})
		return
	}

	// Check if file exists
	if _, err := os.Stat(document.Path); os.IsNotExist(err) {
		logger.Warnf("File not found on disk: %s", document.Path)
		c.JSON(http.StatusNotFound, gin.H{"error": "File not found"})
		return
	}

	// Extract original filename from path (remove UUID prefix)
	filename := filepath.Base(document.Path)
	// Remove UUID prefix (format: "uuid_originalfilename")
	if underscoreIndex := strings.Index(filename, "_"); underscoreIndex != -1 && underscoreIndex < len(filename)-1 {
		filename = filename[underscoreIndex+1:]
	}

	// Set headers for file download
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
	c.Header("Content-Type", "application/octet-stream")

	// Serve the file
	c.File(document.Path)
	logger.Infof("Document downloaded: %s for position %s", documentID, positionID)
}
