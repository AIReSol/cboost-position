package utils

import (
	"time"

	"github.com/ai-resol/cboost-position/internal/logger"
)

// parseDate parses a date string in YYYY-MM-DD format to time.Time
// Returns zero time if the string is empty or invalid
func ParseDate(dateStr string) time.Time {
	if dateStr == "" {
		return time.Time{}
	}

	parsedTime, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		logger.Warnf("Invalid date format: %s, expected YYYY-MM-DD", dateStr)
		return time.Time{}
	}

	return parsedTime
}
