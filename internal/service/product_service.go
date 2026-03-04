package service

import (
	"context"
	"marketplace/internal/generated"
	"marketplace/internal/repository"

	"github.com/google/uuid"
)

type ProductService struct {
	repo *repository.ProductRepository
}

func NewProductService(repo *repository.ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) CreateProduct(ctx context.Context, product *generated.ProductCreate) (*generated.ProductResponse, error) {
	return s.repo.Create(ctx, product)
}

func (s *ProductService) GetProduct(ctx context.Context, id uuid.UUID) (*generated.ProductResponse, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ProductService) ListProducts(ctx context.Context, page, size int, status *generated.ProductStatus, category *string) (*generated.ProductListResponse, error) {
	return s.repo.List(ctx, page, size, status, category)
}

func (s *ProductService) UpdateProduct(ctx context.Context, id uuid.UUID, product *generated.ProductUpdate) (*generated.ProductResponse, error) {
	return s.repo.Update(ctx, id, product)
}

func (s *ProductService) DeleteProduct(ctx context.Context, id uuid.UUID) error {
	return s.repo.SoftDelete(ctx, id)
}
