package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/milesn-create/shopapi/internal/model"
)

const (
	createClientQuery = `INSERT INTO client(id, client_name, client_surname, birthday, gender, registration_date, address_id)
					     VALUES($1, $2, $3, $4, $5, $6, $7)`
	getClientByIDQuery = `SELECT id, client_name, client_surname, birthday, gender, registration_date, address_id
					 	  FROM client
						  WHERE id = $1`
	getClientsByNameAndSurnameQuery = `SELECT id, client_name, client_surname, birthday, gender, registration_date, address_id
									  FROM client 
									  WHERE client_name = $1 AND client_surname = $2`
	deleteClientByIDQuery = `DELETE FROM client WHERE id =$1 RETURNING address_id`
	getAllClientsQuery    = `SELECT id, client_name, client_surname, birthday, gender, registration_date, address_id
					      FROM client
						  ORDER BY registration_date, id
						  LIMIT $1
						  OFFSET $2`
)

type ClientRepository interface {
	Create(ctx context.Context, client model.ClientDAO, address model.AddressDAO) error
	GetByID(ctx context.Context, id uuid.UUID) (model.ClientDAO, error)
	GetByNameAndSurname(ctx context.Context, name, surname string) ([]model.ClientDAO, error)
	DeleteByID(ctx context.Context, id uuid.UUID) error
	GetAll(ctx context.Context, limit, offset *int) ([]model.ClientDAO, error)
}
type clientRepository struct {
	pool *pgxpool.Pool
}

func NewClientRepository(pool *pgxpool.Pool) ClientRepository {
	return &clientRepository{pool: pool}
}
func (r *clientRepository) Create(ctx context.Context, client model.ClientDAO, address model.AddressDAO) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, addAddressQuery, address.ID, address.Country, address.City, address.Street)
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}
	_, err = tx.Exec(ctx, createClientQuery, client.ID, client.Name, client.Surname, client.Birthday, client.Gender, client.RegistrationDate, client.AddressID)
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("create client: %w", err)
	}
	return nil
}
func (r *clientRepository) GetByID(ctx context.Context, id uuid.UUID) (model.ClientDAO, error) {
	rows, err := r.pool.Query(ctx, getClientByIDQuery, id)
	if err != nil {
		return model.ClientDAO{}, fmt.Errorf("get client by id: %w", err)
	}
	client, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.ClientDAO])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ClientDAO{}, fmt.Errorf("get client by id: %w", ErrNotFound)
		}
		return model.ClientDAO{}, fmt.Errorf("get client by id: %w", err)
	}
	return client, nil
}
func (r *clientRepository) GetByNameAndSurname(ctx context.Context, name, surname string) ([]model.ClientDAO, error) {
	rows, err := r.pool.Query(ctx, getClientsByNameAndSurnameQuery, name, surname)
	if err != nil {
		return []model.ClientDAO{}, fmt.Errorf("get clients by name and surname: %w", err)
	}
	clients, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.ClientDAO])
	if err != nil {
		return []model.ClientDAO{}, fmt.Errorf("get clients by name and surname: %w", err)
	}
	if clients == nil {
		return []model.ClientDAO{}, nil
	}
	return clients, nil
}
func (r *clientRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("delete client by id: %w", err)
	}
	defer tx.Rollback(ctx)
	var addressID uuid.UUID
	err = tx.QueryRow(ctx, deleteClientByIDQuery, id).Scan(&addressID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("delete client by id: %w", ErrNotFound)
		}
		return fmt.Errorf("delete client by id: %w", err)
	}
	_, err = tx.Exec(ctx, deleteAddressByIDQuery, addressID)
	if err != nil {
		return fmt.Errorf("delete client by id: %w", err)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("delete client by id: %w", err)
	}
	return nil
}
func (r *clientRepository) GetAll(ctx context.Context, limit, offset *int) ([]model.ClientDAO, error) {
	rows, err := r.pool.Query(ctx, getAllClientsQuery, limit, offset)
	if err != nil {
		return []model.ClientDAO{}, fmt.Errorf("get all clients: %w", err)
	}
	clients, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.ClientDAO])
	if err != nil {
		return []model.ClientDAO{}, fmt.Errorf("get all clients: %w", err)
	}
	if clients == nil {
		return []model.ClientDAO{}, nil
	}
	return clients, nil
}
