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

type ClientService interface {
	Create(ctx context.Context, clientDTO model.ClientDTO) (model.ClientDTO, error)
	GetByNameAndSurname(ctx context.Context, name, surname string) ([]model.ClientDTO, error)
	GetAll(ctx context.Context, limit, offset *int) ([]model.ClientDTO, error)
	UpdateAddress(ctx context.Context, id uuid.UUID, addressDTO model.AddressDTO) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
type clientService struct {
	repoAdd repository.AddressRepository
	repoCli repository.ClientRepository
}

func NewClientService(repoAdd repository.AddressRepository, repoCli repository.ClientRepository) ClientService {
	return &clientService{repoAdd: repoAdd, repoCli: repoCli}
}
func (s *clientService) Create(ctx context.Context, clientDTO model.ClientDTO) (model.ClientDTO, error) {
	addressDAO := mapper.ToAddressDAO(clientDTO.Address)
	clientDAO, err := mapper.ToClientDAO(clientDTO)
	if err != nil {
		return model.ClientDTO{}, err
	}
	addressDAO.ID = uuid.New()
	clientDAO.ID = uuid.New()
	clientDAO.AddressID = addressDAO.ID
	clientDAO.RegistrationDate = time.Now()
	err = s.repoCli.Create(ctx, clientDAO, addressDAO)
	if err != nil {
		return model.ClientDTO{}, err
	}
	return mapper.ToClientDTO(clientDAO, addressDAO), nil
}
func (s *clientService) GetByNameAndSurname(ctx context.Context, name, surname string) ([]model.ClientDTO, error) {
	clientsDAO, err := s.repoCli.GetByNameAndSurname(ctx, name, surname)
	if err != nil {
		return []model.ClientDTO{}, err
	}
	return s.toDTOs(ctx, clientsDAO)
}
func (s *clientService) GetAll(ctx context.Context, limit, offset *int) ([]model.ClientDTO, error) {
	if (limit != nil && *limit < 0) || (offset != nil && *offset < 0) {
		return []model.ClientDTO{}, fmt.Errorf("get all clients: %w", ErrInvalidPagination)
	}
	clientsDAO, err := s.repoCli.GetAll(ctx, limit, offset)
	if err != nil {
		return []model.ClientDTO{}, err
	}
	return s.toDTOs(ctx, clientsDAO)
}
func (s *clientService) toDTOs(ctx context.Context, clientsDAO []model.ClientDAO) ([]model.ClientDTO, error) {
	clientsDTO := make([]model.ClientDTO, 0, len(clientsDAO))
	for i := range len(clientsDAO) {
		addressDAO, err := s.repoAdd.GetByID(ctx, clientsDAO[i].AddressID)
		if err != nil {
			return []model.ClientDTO{}, err
		}
		clientDTO := mapper.ToClientDTO(clientsDAO[i], addressDAO)
		clientsDTO = append(clientsDTO, clientDTO)
	}
	return clientsDTO, nil
}
func (s *clientService) UpdateAddress(ctx context.Context, id uuid.UUID, addressDTO model.AddressDTO) error {
	clientDAO, err := s.repoCli.GetByID(ctx, id)
	if err != nil {
		return err
	}
	addressDAO := mapper.ToAddressDAO(addressDTO)
	addressDAO.ID = clientDAO.AddressID
	err = s.repoAdd.Update(ctx, addressDAO)
	if err != nil {
		return err
	}
	return nil
}
func (s *clientService) DeleteByID(ctx context.Context, id uuid.UUID) error {
	err := s.repoCli.DeleteByID(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
