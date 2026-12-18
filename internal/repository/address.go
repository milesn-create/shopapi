package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/milesn-create/shopapi/internal/model"
)

const (
	addAddressQuery = "INSERT INTO address(id, country, city, street) VALUES($1, $2, $3, $4)"
)

type AddressRepository interface {
	Create(ctx context.Context, address model.AddressDAO) error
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
