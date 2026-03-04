package errors

import (
	"fmt"
	"marketplace/internal/generated"
)

// Error codes as defined in OpenAPI specification
const (
	ProductNotFound   = "PRODUCT_NOT_FOUND"
	ProductInactive   = "PRODUCT_INACTIVE"
	ValidationError   = "VALIDATION_ERROR"
)

// AppError represents an application error with code and details
type AppError struct {
	Code    string
	Message string
	Details map[string]interface{}
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// NewAppError creates a new application error
func NewAppError(code, message string, details map[string]interface{}) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Details: details,
	}
}

// ToErrorResponse converts AppError to generated ErrorResponse
func (e *AppError) ToErrorResponse() generated.ErrorResponse {
	resp := generated.ErrorResponse{
		ErrorCode: e.Code,
		Message:   e.Message,
	}
	if e.Details != nil {
		resp.Details = &e.Details
	}
	return resp
}

// Common error constructors

func NewProductNotFound(id string) *AppError {
	return NewAppError(
		ProductNotFound,
		"Product not found",
		map[string]interface{}{"product_id": id},
	)
}

func NewValidationError(message string, fieldErrors []FieldError) *AppError {
	details := make(map[string]interface{})
	if len(fieldErrors) > 0 {
		fields := make([]map[string]string, len(fieldErrors))
		for i, fe := range fieldErrors {
			fields[i] = map[string]string{
				"field":     fe.Field,
				"violation": fe.Violation,
			}
		}
		details["fields"] = fields
	}
	return NewAppError(ValidationError, message, details)
}

// FieldError represents a validation error for a specific field
type FieldError struct {
	Field     string
	Violation string
}
