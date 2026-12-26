package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/milesn-create/shopapi/internal/mapper"
	"github.com/milesn-create/shopapi/internal/model"
	"github.com/milesn-create/shopapi/internal/repository"
)

type ProductService interface {
	GetByID(ctx context.Context, id uuid.UUID) (model.ProductDTO, error)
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
