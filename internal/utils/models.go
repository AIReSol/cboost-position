package utils

import (
	"reflect"
	"strings"
)

// GetModelFields returns the database column names for a given struct model
// Only accepts pointers to structs (e.g., &models.Position{})
func GetModelFields(model interface{}) []string {
	t := reflect.TypeOf(model)

	// Ensure the input is a pointer
	if t.Kind() != reflect.Ptr {
		return []string{} // Return empty slice for non-pointer types
	}

	// Get the underlying element type
	t = t.Elem()

	// Ensure the underlying type is a struct
	if t.Kind() != reflect.Struct {
		return []string{} // Return empty slice for non-struct types
	}

	var fields []string
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		jsonTag := field.Tag.Get("json")
		if jsonTag != "" && jsonTag != "-" {
			// Remove omitempty and other options, keep only field name
			fieldName := strings.Split(jsonTag, ",")[0]
			fields = append(fields, fieldName)
		}
	}

	return fields
}
