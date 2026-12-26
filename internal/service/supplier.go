package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/milesn-create/shopapi/internal/mapper"
	"github.com/milesn-create/shopapi/internal/model"
	"github.com/milesn-create/shopapi/internal/repository"
)

type SupplierService interface {
	Create(ctx context.Context, supplierDTO model.SupplierDTO) (model.SupplierDTO, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.SupplierDTO, error)
	GetAll(ctx context.Context) ([]model.SupplierDTO, error)
	UpdateAddress(ctx context.Context, id uuid.UUID, addressDTO model.AddressDTO) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
type supplierService struct {
	repoAdd  repository.AddressRepository
	repoSupp repository.SupplierRepository
}

func NewSupplierService(repoAdd repository.AddressRepository, repoSupp repository.SupplierRepository) SupplierService {
	return &supplierService{repoAdd: repoAdd, repoSupp: repoSupp}
}
func (s *supplierService) Create(ctx context.Context, supplierDTO model.SupplierDTO) (model.SupplierDTO, error) {
	supplierDAO := mapper.ToSupplierDAO(supplierDTO)
	addressDAO := mapper.ToAddressDAO(supplierDTO.Address)
	supplierDAO.ID = uuid.New()
	addressDAO.ID = uuid.New()
	supplierDAO.AddressID = addressDAO.ID
	err := s.repoSupp.Create(ctx, supplierDAO, addressDAO)
	if err != nil {
		return model.SupplierDTO{}, err
	}
	return mapper.ToSupplierDTO(supplierDAO, addressDAO), nil
}
func (s *supplierService) GetByID(ctx context.Context, id uuid.UUID) (model.SupplierDTO, error) {
	supplierDAO, err := s.repoSupp.GetByID(ctx, id)
	if err != nil {
		return model.SupplierDTO{}, err
	}
	addressDAO, err := s.repoAdd.GetByID(ctx, supplierDAO.AddressID)
	if err != nil {
		return model.SupplierDTO{}, err
	}
	return mapper.ToSupplierDTO(supplierDAO, addressDAO), nil
}
func (s *supplierService) GetAll(ctx context.Context) ([]model.SupplierDTO, error) {
	suppliers, err := s.repoSupp.GetAll(ctx)
	if err != nil {
		return []model.SupplierDTO{}, err
	}
	result := make([]model.SupplierDTO, 0, len(suppliers))
	for i := range len(suppliers) {
		addressDAO, err := s.repoAdd.GetByID(ctx, suppliers[i].AddressID)
		if err != nil {
			return []model.SupplierDTO{}, err
		}
		result = append(result, mapper.ToSupplierDTO(suppliers[i], addressDAO))
	}
	return result, nil
}
func (s *supplierService) UpdateAddress(ctx context.Context, id uuid.UUID, addressDTO model.AddressDTO) error {
	supplierDAO, err := s.repoSupp.GetByID(ctx, id)
	if err != nil {
		return err
	}
	addressDAO := mapper.ToAddressDAO(addressDTO)
	addressDAO.ID = supplierDAO.AddressID
	err = s.repoAdd.Update(ctx, addressDAO)
	if err != nil {
		return err
	}
	return nil
}
func (s *supplierService) DeleteByID(ctx context.Context, id uuid.UUID) error {
	err := s.repoSupp.DeleteByID(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
