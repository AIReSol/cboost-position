package models

import (
	"time"
)

// PositionStatus represents the predefined status options for job positions
type PositionStatus string

const (
	ProjectStatusOpen    PositionStatus = "open"
	ProjectStatusClosed  PositionStatus = "closed"
	ProjectStatusExpired PositionStatus = "expired"
)

// GetValidStatuses returns all valid position status options
func GetValidStatuses() []PositionStatus {
	return []PositionStatus{
		ProjectStatusOpen,
		ProjectStatusClosed,
		ProjectStatusExpired,
	}
}

// IsValidStatus checks if the provided status is valid
func IsValidStatus(status string) bool {
	for _, validStatus := range GetValidStatuses() {
		if string(validStatus) == status {
			return true
		}
	}
	return false
}

type Position struct {
	ID           string         `json:"id" gorm:"primaryKey"`
	Title        string         `json:"title" gorm:"not null"`
	Location     string         `json:"location"`
	Company      string         `json:"company"`
	URL          string         `json:"url"`
	Status       PositionStatus `json:"status" gorm:"type:varchar(20);default:'open'"`
	ContactName  string         `json:"contact_name"`
	ContactPhone string         `json:"contact_phone"`
	ContactEmail string         `json:"contact_email"`
	Documents    []Document     `json:"documents" gorm:"foreignKey:PositionID"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

type Document struct {
	ID          string    `json:"id" gorm:"primaryKey"`
	PositionID  string    `json:"position_id" gorm:"not null"`
	Description string    `json:"description"`
	Path        string    `json:"path" gorm:"not null"`
	URL         string    `json:"url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PositionResponse struct {
	ID           string             `json:"id"`
	Title        string             `json:"title"`
	Location     string             `json:"location"`
	Company      string             `json:"company"`
	URL          string             `json:"url"`
	Status       string             `json:"status"`
	ContactName  string             `json:"contact_name"`
	ContactPhone string             `json:"contact_phone"`
	ContactEmail string             `json:"contact_email"`
	Documents    []DocumentResponse `json:"documents"`
	CreatedAt    time.Time          `json:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at"`
}

type DocumentResponse struct {
	ID          string    `json:"id"`
	Description string    `json:"description"`
	Path        string    `json:"path"`
	URL         string    `json:"url"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ToResponse converts Position to PositionResponse
func (p *Position) ToResponse() *PositionResponse {
	documentResponses := make([]DocumentResponse, len(p.Documents))
	for i, doc := range p.Documents {
		documentResponses[i] = DocumentResponse{
			ID:          doc.ID,
			Description: doc.Description,
			Path:        doc.Path,
			URL:         doc.URL,
			CreatedAt:   doc.CreatedAt,
			UpdatedAt:   doc.UpdatedAt,
		}
	}

	return &PositionResponse{
		ID:           p.ID,
		Title:        p.Title,
		Location:     p.Location,
		Company:      p.Company,
		URL:          p.URL,
		Status:       string(p.Status),
		ContactName:  p.ContactName,
		ContactPhone: p.ContactPhone,
		ContactEmail: p.ContactEmail,
		Documents:    documentResponses,
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}
