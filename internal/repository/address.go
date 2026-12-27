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
	addAddressQuery    = `INSERT INTO address(id, country, city, street) VALUES($1, $2, $3, $4)`
	updateAddressQuery = `UPDATE address SET country = $1, city = $2, street = $3
							WHERE id = $4`
	getAddressByIDQuery = `SELECT id ,country, city, street
						   FROM address
						   WHERE id = $1`
	deleteAddressByIDQuery = `DELETE FROM address WHERE id = $1`
)

type AddressRepository interface {
	Create(ctx context.Context, address model.AddressDAO) error
	Update(ctx context.Context, address model.AddressDAO) error
	GetByID(ctx context.Context, id uuid.UUID) (model.AddressDAO, error)
}
type addressRepository struct {
	pool *pgxpool.Pool
}

func NewAddressRepository(pool *pgxpool.Pool) AddressRepository {
	return &addressRepository{pool: pool}
}
func (r *addressRepository) Create(ctx context.Context, address model.AddressDAO) error {
	_, err := r.pool.Exec(ctx, addAddressQuery, address.ID, address.Country, address.City, address.Street)
	if err != nil {
		return fmt.Errorf("create address: %w", err)
	}
	return nil
}
func (r *addressRepository) Update(ctx context.Context, address model.AddressDAO) error {
	tag, err := r.pool.Exec(ctx, updateAddressQuery, address.Country, address.City, address.Street, address.ID)
	if err != nil {
		return fmt.Errorf("update address: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("update address: %w", ErrNotFound)
	}
	return nil
}
func (r *addressRepository) GetByID(ctx context.Context, id uuid.UUID) (model.AddressDAO, error) {
	rows, err := r.pool.Query(ctx, getAddressByIDQuery, id)
	if err != nil {
		return model.AddressDAO{}, fmt.Errorf("get address by id: %w", err)
	}
	address, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.AddressDAO])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.AddressDAO{}, fmt.Errorf("get address by id: %w", ErrNotFound)
		}
		return model.AddressDAO{}, fmt.Errorf("get address by id: %w", err)
	}
	return address, nil
}
