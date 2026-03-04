package handler

import (
	"encoding/json"
	"marketplace/internal/errors"
	"marketplace/internal/generated"
	"marketplace/internal/service"
	"marketplace/internal/validator"
	"net/http"

	"github.com/google/uuid"
)

type ProductHandler struct {
	service   *service.ProductService
	validator *validator.Validator
}

func NewProductHandler(service *service.ProductService) *ProductHandler {
	return &ProductHandler{
		service:   service,
		validator: validator.NewValidator(),
	}
}

// CreateProduct implements POST /products
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req generated.ProductCreate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		appErr := errors.NewValidationError("Invalid request body", []errors.FieldError{
			{Field: "body", Violation: "must be valid JSON"},
		})
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	// Validate request according to OpenAPI spec
	if appErr := h.validator.ValidateProductCreate(&req); appErr != nil {
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	product, err := h.service.CreateProduct(r.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			writeErrorResponse(w, getHTTPStatusForError(appErr.Code), appErr)
		} else {
			appErr := errors.NewAppError("INTERNAL_ERROR", "Failed to create product", nil)
			writeErrorResponse(w, http.StatusInternalServerError, appErr)
		}
		return
	}

	writeJSON(w, http.StatusCreated, product)
}

// GetProduct implements GET /products/{id}
func (h *ProductHandler) GetProduct(w http.ResponseWriter, r *http.Request, id string) {
	// Validate UUID format
	if appErr := h.validator.ValidateUUID(id); appErr != nil {
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	productID, err := uuid.Parse(id)
	if err != nil {
		appErr := errors.NewValidationError("Invalid product ID", []errors.FieldError{
			{Field: "id", Violation: "must be a valid UUID"},
		})
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	product, err := h.service.GetProduct(r.Context(), productID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			writeErrorResponse(w, getHTTPStatusForError(appErr.Code), appErr)
		} else {
			appErr := errors.NewAppError("INTERNAL_ERROR", "Failed to get product", nil)
			writeErrorResponse(w, http.StatusInternalServerError, appErr)
		}
		return
	}

	if product == nil {
		appErr := errors.NewProductNotFound(id)
		writeErrorResponse(w, http.StatusNotFound, appErr)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

// ListProducts implements GET /products
func (h *ProductHandler) ListProducts(w http.ResponseWriter, r *http.Request, params generated.ListProductsParams) {
	// Validate pagination parameters
	if appErr := h.validator.ValidatePaginationParams(params.Page, params.Size); appErr != nil {
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	// Validate status if provided
	if appErr := h.validator.ValidateStatus(params.Status); appErr != nil {
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	page := 0
	if params.Page != nil {
		page = *params.Page
	}

	size := 20
	if params.Size != nil {
		size = *params.Size
	}

	products, err := h.service.ListProducts(r.Context(), page, size, params.Status, params.Category)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			writeErrorResponse(w, getHTTPStatusForError(appErr.Code), appErr)
		} else {
			appErr := errors.NewAppError("INTERNAL_ERROR", "Failed to list products", nil)
			writeErrorResponse(w, http.StatusInternalServerError, appErr)
		}
		return
	}

	writeJSON(w, http.StatusOK, products)
}

// UpdateProduct implements PUT /products/{id}
func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request, id string) {
	// Validate UUID format
	if appErr := h.validator.ValidateUUID(id); appErr != nil {
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	productID, err := uuid.Parse(id)
	if err != nil {
		appErr := errors.NewValidationError("Invalid product ID", []errors.FieldError{
			{Field: "id", Violation: "must be a valid UUID"},
		})
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	var req generated.ProductUpdate
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		appErr := errors.NewValidationError("Invalid request body", []errors.FieldError{
			{Field: "body", Violation: "must be valid JSON"},
		})
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	// Validate request according to OpenAPI spec
	if appErr := h.validator.ValidateProductUpdate(&req); appErr != nil {
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	product, err := h.service.UpdateProduct(r.Context(), productID, &req)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			writeErrorResponse(w, getHTTPStatusForError(appErr.Code), appErr)
		} else {
			appErr := errors.NewAppError("INTERNAL_ERROR", "Failed to update product", nil)
			writeErrorResponse(w, http.StatusInternalServerError, appErr)
		}
		return
	}

	if product == nil {
		appErr := errors.NewProductNotFound(id)
		writeErrorResponse(w, http.StatusNotFound, appErr)
		return
	}

	writeJSON(w, http.StatusOK, product)
}

// DeleteProduct implements DELETE /products/{id}
func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request, id string) {
	// Validate UUID format
	if appErr := h.validator.ValidateUUID(id); appErr != nil {
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	productID, err := uuid.Parse(id)
	if err != nil {
		appErr := errors.NewValidationError("Invalid product ID", []errors.FieldError{
			{Field: "id", Violation: "must be a valid UUID"},
		})
		writeErrorResponse(w, http.StatusBadRequest, appErr)
		return
	}

	// Check if product exists before deleting
	existing, err := h.service.GetProduct(r.Context(), productID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			writeErrorResponse(w, getHTTPStatusForError(appErr.Code), appErr)
		} else {
			appErr := errors.NewAppError("INTERNAL_ERROR", "Failed to check product", nil)
			writeErrorResponse(w, http.StatusInternalServerError, appErr)
		}
		return
	}

	if existing == nil {
		appErr := errors.NewProductNotFound(id)
		writeErrorResponse(w, http.StatusNotFound, appErr)
		return
	}

	err = h.service.DeleteProduct(r.Context(), productID)
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			writeErrorResponse(w, getHTTPStatusForError(appErr.Code), appErr)
		} else {
			appErr := errors.NewAppError("INTERNAL_ERROR", "Failed to delete product", nil)
			writeErrorResponse(w, http.StatusInternalServerError, appErr)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// Helper functions

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeErrorResponse(w http.ResponseWriter, status int, appErr *errors.AppError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(appErr.ToErrorResponse())
}

func getHTTPStatusForError(errorCode string) int {
	switch errorCode {
	case errors.ProductNotFound:
		return http.StatusNotFound
	case errors.ValidationError:
		return http.StatusBadRequest
	case errors.ProductInactive:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}
