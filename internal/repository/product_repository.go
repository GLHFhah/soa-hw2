package repository

import (
	"context"
	"database/sql"
	"fmt"
	"marketplace/internal/generated"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, product *generated.ProductCreate) (*generated.ProductResponse, error) {
	query := `
		INSERT INTO products (name, description, price, stock, category, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, name, description, price, stock, category, status, created_at, updated_at
	`

	var resp generated.ProductResponse
	var description sql.NullString

	err := r.db.QueryRow(ctx, query,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.Category,
		product.Status,
	).Scan(
		&resp.Id,
		&resp.Name,
		&description,
		&resp.Price,
		&resp.Stock,
		&resp.Category,
		&resp.Status,
		&resp.CreatedAt,
		&resp.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	if description.Valid {
		resp.Description = &description.String
	}

	return &resp, nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id uuid.UUID) (*generated.ProductResponse, error) {
	query := `
		SELECT id, name, description, price, stock, category, status, created_at, updated_at
		FROM products
		WHERE id = $1
	`

	var resp generated.ProductResponse
	var description sql.NullString

	err := r.db.QueryRow(ctx, query, id).Scan(
		&resp.Id,
		&resp.Name,
		&description,
		&resp.Price,
		&resp.Stock,
		&resp.Category,
		&resp.Status,
		&resp.CreatedAt,
		&resp.UpdatedAt,
	)

	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	if description.Valid {
		resp.Description = &description.String
	}

	return &resp, nil
}

func (r *ProductRepository) List(ctx context.Context, page, size int, status *generated.ProductStatus, category *string) (*generated.ProductListResponse, error) {
	// Build query with filters
	var conditions []string
	var args []interface{}
	argIndex := 1

	if status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *status)
		argIndex++
	}

	if category != nil && *category != "" {
		conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
		args = append(args, *category)
		argIndex++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Count total elements
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM products %s", whereClause)
	var totalElements int
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&totalElements)
	if err != nil {
		return nil, fmt.Errorf("failed to count products: %w", err)
	}

	// Get paginated results
	offset := page * size
	listQuery := fmt.Sprintf(`
		SELECT id, name, description, price, stock, category, status, created_at, updated_at
		FROM products
		%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argIndex, argIndex+1)

	args = append(args, size, offset)

	rows, err := r.db.Query(ctx, listQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	defer rows.Close()

	var items []generated.ProductResponse
	for rows.Next() {
		var product generated.ProductResponse
		var description sql.NullString

		err := rows.Scan(
			&product.Id,
			&product.Name,
			&description,
			&product.Price,
			&product.Stock,
			&product.Category,
			&product.Status,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}

		if description.Valid {
			product.Description = &description.String
		}

		items = append(items, product)
	}

	if items == nil {
		items = []generated.ProductResponse{}
	}

	return &generated.ProductListResponse{
		Items:         items,
		TotalElements: totalElements,
		Page:          page,
		Size:          size,
	}, nil
}

func (r *ProductRepository) Update(ctx context.Context, id uuid.UUID, product *generated.ProductUpdate) (*generated.ProductResponse, error) {
	query := `
		UPDATE products
		SET name = $1, description = $2, price = $3, stock = $4, category = $5, status = $6
		WHERE id = $7
		RETURNING id, name, description, price, stock, category, status, created_at, updated_at
	`

	var resp generated.ProductResponse
	var description sql.NullString

	err := r.db.QueryRow(ctx, query,
		product.Name,
		product.Description,
		product.Price,
		product.Stock,
		product.Category,
		product.Status,
		id,
	).Scan(
		&resp.Id,
		&resp.Name,
		&description,
		&resp.Price,
		&resp.Stock,
		&resp.Category,
		&resp.Status,
		&resp.CreatedAt,
		&resp.UpdatedAt,
	)

	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	if description.Valid {
		resp.Description = &description.String
	}

	return &resp, nil
}

func (r *ProductRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	query := `
		UPDATE products
		SET status = 'ARCHIVED', updated_at = $1
		WHERE id = $2
	`

	result, err := r.db.Exec(ctx, query, time.Now(), id)
	if err != nil {
		return fmt.Errorf("failed to soft delete product: %w", err)
	}

	if result.RowsAffected() == 0 {
		return nil // Product not found
	}

	return nil
}
