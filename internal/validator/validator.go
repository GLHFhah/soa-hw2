package validator

import (
	"fmt"
	"marketplace/internal/errors"
	"marketplace/internal/generated"
	"regexp"
	"strings"
)

// Validator validates request data according to OpenAPI specification
type Validator struct{}

func NewValidator() *Validator {
	return &Validator{}
}

// ValidateProductCreate validates ProductCreate request
func (v *Validator) ValidateProductCreate(product *generated.ProductCreate) *errors.AppError {
	var fieldErrors []errors.FieldError

	// Validate name
	if product.Name == "" {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "name",
			Violation: "must not be empty",
		})
	} else if len(product.Name) < 1 || len(product.Name) > 255 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "name",
			Violation: "length must be between 1 and 255",
		})
	}

	// Validate description
	if product.Description != nil && len(*product.Description) > 4000 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "description",
			Violation: "length must not exceed 4000",
		})
	}

	// Validate price
	if product.Price <= 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "price",
			Violation: "must be greater than 0",
		})
	}
	if product.Price < 0.01 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "price",
			Violation: "minimum value is 0.01",
		})
	}

	// Validate stock
	if product.Stock < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "stock",
			Violation: "must be greater than or equal to 0",
		})
	}

	// Validate category
	if product.Category == "" {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "category",
			Violation: "must not be empty",
		})
	} else if len(product.Category) < 1 || len(product.Category) > 100 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "category",
			Violation: "length must be between 1 and 100",
		})
	}

	// Validate status
	if !v.isValidStatus(string(product.Status)) {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "status",
			Violation: "must be one of: ACTIVE, INACTIVE, ARCHIVED",
		})
	}

	if len(fieldErrors) > 0 {
		return errors.NewValidationError("Validation failed", fieldErrors)
	}

	return nil
}

// ValidateProductUpdate validates ProductUpdate request
func (v *Validator) ValidateProductUpdate(product *generated.ProductUpdate) *errors.AppError {
	var fieldErrors []errors.FieldError

	// Validate name
	if product.Name == "" {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "name",
			Violation: "must not be empty",
		})
	} else if len(product.Name) < 1 || len(product.Name) > 255 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "name",
			Violation: "length must be between 1 and 255",
		})
	}

	// Validate description
	if product.Description != nil && len(*product.Description) > 4000 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "description",
			Violation: "length must not exceed 4000",
		})
	}

	// Validate price
	if product.Price <= 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "price",
			Violation: "must be greater than 0",
		})
	}
	if product.Price < 0.01 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "price",
			Violation: "minimum value is 0.01",
		})
	}

	// Validate stock
	if product.Stock < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "stock",
			Violation: "must be greater than or equal to 0",
		})
	}

	// Validate category
	if product.Category == "" {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "category",
			Violation: "must not be empty",
		})
	} else if len(product.Category) < 1 || len(product.Category) > 100 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "category",
			Violation: "length must be between 1 and 100",
		})
	}

	// Validate status
	if !v.isValidStatus(string(product.Status)) {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "status",
			Violation: "must be one of: ACTIVE, INACTIVE, ARCHIVED",
		})
	}

	if len(fieldErrors) > 0 {
		return errors.NewValidationError("Validation failed", fieldErrors)
	}

	return nil
}

// ValidateUUID validates UUID format
func (v *Validator) ValidateUUID(id string) *errors.AppError {
	uuidRegex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	if !uuidRegex.MatchString(strings.ToLower(id)) {
		return errors.NewValidationError(
			"Invalid UUID format",
			[]errors.FieldError{{Field: "id", Violation: "must be a valid UUID"}},
		)
	}
	return nil
}

// ValidatePaginationParams validates pagination parameters
func (v *Validator) ValidatePaginationParams(page, size *int) *errors.AppError {
	var fieldErrors []errors.FieldError

	if page != nil && *page < 0 {
		fieldErrors = append(fieldErrors, errors.FieldError{
			Field:     "page",
			Violation: "must be greater than or equal to 0",
		})
	}

	if size != nil {
		if *size < 1 {
			fieldErrors = append(fieldErrors, errors.FieldError{
				Field:     "size",
				Violation: "must be greater than or equal to 1",
			})
		}
		if *size > 100 {
			fieldErrors = append(fieldErrors, errors.FieldError{
				Field:     "size",
				Violation: "must not exceed 100",
			})
		}
	}

	if len(fieldErrors) > 0 {
		return errors.NewValidationError("Invalid pagination parameters", fieldErrors)
	}

	return nil
}

// isValidStatus checks if status is valid
func (v *Validator) isValidStatus(status string) bool {
	validStatuses := map[string]bool{
		"ACTIVE":   true,
		"INACTIVE": true,
		"ARCHIVED": true,
	}
	return validStatuses[status]
}

// ValidateStatus validates product status enum
func (v *Validator) ValidateStatus(status *generated.ProductStatus) *errors.AppError {
	if status != nil && !v.isValidStatus(string(*status)) {
		return errors.NewValidationError(
			"Invalid status",
			[]errors.FieldError{{
				Field:     "status",
				Violation: "must be one of: ACTIVE, INACTIVE, ARCHIVED",
			}},
		)
	}
	return nil
}

// SanitizeString removes leading/trailing whitespace and validates length
func (v *Validator) SanitizeString(s string, fieldName string, minLen, maxLen int) (string, *errors.AppError) {
	trimmed := strings.TrimSpace(s)
	
	if len(trimmed) < minLen {
		return "", errors.NewValidationError(
			fmt.Sprintf("Field %s is too short", fieldName),
			[]errors.FieldError{{
				Field:     fieldName,
				Violation: fmt.Sprintf("minimum length is %d", minLen),
			}},
		)
	}
	
	if len(trimmed) > maxLen {
		return "", errors.NewValidationError(
			fmt.Sprintf("Field %s is too long", fieldName),
			[]errors.FieldError{{
				Field:     fieldName,
				Violation: fmt.Sprintf("maximum length is %d", maxLen),
			}},
		)
	}
	
	return trimmed, nil
}
