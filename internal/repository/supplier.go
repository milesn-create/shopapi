package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/milesn-create/shopapi/internal/model"
)

const (
	createSupplierQuery = `INSERT INTO supplier(id, name, address_id, phone_number)
						   VALUES($1, $2, $3, $4)`
)

type SupplierRepository interface {
	Create(ctx context.Context, supplier model.SupplierDAO) error
}
type supplierRepository struct {
	pool *pgxpool.Pool
}

func NewSupplierRepository(pool *pgxpool.Pool) SupplierRepository {
	return &supplierRepository{pool: pool}
}
func (r *supplierRepository) Create(ctx context.Context, supplier model.SupplierDAO) error {
	_, err := r.pool.Exec(ctx, createSupplierQuery, supplier.ID, supplier.Name, supplier.AddressID, supplier.PhoneNumber)
	if err != nil {
		return fmt.Errorf("create supplier: %w", err)
	}
	return nil

}
