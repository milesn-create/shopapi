package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/milesn-create/shopapi/internal/mapper"
	"github.com/milesn-create/shopapi/internal/model"
	"github.com/milesn-create/shopapi/internal/repository"
)

type ProductService interface {
	GetByID(ctx context.Context, id uuid.UUID) (model.ProductDTO, error)
	Create(ctx context.Context, productDTO model.ProductDTO) (model.ProductDTO, error)
	GetAvailable(ctx context.Context) ([]model.ProductDTO, error)
	DecreaseStock(ctx context.Context, id uuid.UUID, amount int) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}
func (s *productService) GetByID(ctx context.Context, id uuid.UUID) (model.ProductDTO, error) {
	productDAO, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return model.ProductDTO{}, err
	}
	return mapper.ToProductDTO(productDAO), nil
}
func (s *productService) Create(ctx context.Context, productDTO model.ProductDTO) (model.ProductDTO, error) {
	if productDTO.Price.IsNegative() {
		return model.ProductDTO{}, fmt.Errorf("create product: %w", ErrNegativePrice)
	}
	productDTO.Price = productDTO.Price.Round(2)
	productDAO, err := mapper.ToProductDAO(productDTO)
	if err != nil {
		return model.ProductDTO{}, err
	}
	productDAO.ID = uuid.New()
	productDAO.LastUpdateDate = time.Now()
	err = s.repo.Create(ctx, productDAO)
	if err != nil {
		return model.ProductDTO{}, err
	}
	return mapper.ToProductDTO(productDAO), nil
}
func (s *productService) GetAvailable(ctx context.Context) ([]model.ProductDTO, error) {
	products, err := s.repo.GetAvailable(ctx)
	if err != nil {
		return []model.ProductDTO{}, err
	}
	result := make([]model.ProductDTO, 0, len(products))
	for i := range products {
		result = append(result, mapper.ToProductDTO(products[i]))
	}
	return result, nil
}
func (s *productService) DecreaseStock(ctx context.Context, id uuid.UUID, amount int) error {
	if amount <= 0 {
		return fmt.Errorf("decrease stock: %w", ErrInvalidAmount)
	}
	err := s.repo.DecreaseStock(ctx, id, amount)
	if err != nil {
		return err
	}
	return nil
}
func (s *productService) DeleteByID(ctx context.Context, id uuid.UUID) error {
	err := s.repo.DeleteByID(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
