package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/milesn-create/shopapi/internal/mapper"
	"github.com/milesn-create/shopapi/internal/model"
	"github.com/milesn-create/shopapi/internal/repository"
)

type ImageService interface {
	Create(ctx context.Context, data []byte, productID uuid.UUID) (model.ImageDTO, error)
	GetByID(ctx context.Context, id uuid.UUID) ([]byte, error)
	GetByProductID(ctx context.Context, productID uuid.UUID) ([]byte, error)
	Update(ctx context.Context, id uuid.UUID, data []byte) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
type imageService struct {
	repo repository.ImageRepository
}

func NewImageService(repo repository.ImageRepository) ImageService {
	return &imageService{repo: repo}
}
func (s *imageService) Create(ctx context.Context, data []byte, productID uuid.UUID) (model.ImageDTO, error) {
	imageID := uuid.New()
	if len(data) == 0 {
		return model.ImageDTO{}, fmt.Errorf("create image: %w", ErrEmptyImage)
	}
	var imageDAO = model.ImageDAO{ID: imageID, Data: data}
	err := s.repo.Create(ctx, imageDAO, productID)
	if err != nil {
		return model.ImageDTO{}, err
	}
	return mapper.ToImageDTO(imageDAO), nil
}
func (s *imageService) GetByID(ctx context.Context, id uuid.UUID) ([]byte, error) {
	imageDAO, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return []byte{}, err
	}
	return imageDAO.Data, nil
}
func (s *imageService) GetByProductID(ctx context.Context, productID uuid.UUID) ([]byte, error) {
	imageDAO, err := s.repo.GetByProductID(ctx, productID)
	if err != nil {
		return []byte{}, err
	}
	return imageDAO.Data, nil
}
func (s *imageService) Update(ctx context.Context, id uuid.UUID, data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("update image: %w", ErrEmptyImage)
	}
	imageDAO := model.ImageDAO{ID: id, Data: data}
	err := s.repo.Update(ctx, imageDAO)
	if err != nil {
		return err
	}
	return nil
}
func (s *imageService) DeleteByID(ctx context.Context, id uuid.UUID) error {
	err := s.repo.DeleteByID(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
