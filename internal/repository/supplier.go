package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/milesn-create/shopapi/internal/model"
)

const (
	createSupplierQuery = `INSERT INTO supplier(id, name, address_id, phone_number)
						   VALUES($1, $2, $3, $4)`
	getSupplierByIDQuery = `SELECT id, name, address_id, phone_number
					FROM supplier
					WHERE id = $1`
	getAllSuppliersQuery = `SELECT id, name, address_id, phone_number
					   FROM supplier`
	deleteSupplierByIDQuery = `DELETE FROM supplier WHERE id = $1 RETURNING address_id`
)

type SupplierRepository interface {
	Create(ctx context.Context, supplier model.SupplierDAO, address model.AddressDAO) error
	GetByID(ctx context.Context, id uuid.UUID) (model.SupplierDAO, error)
	GetAll(ctx context.Context) ([]model.SupplierDAO, error)
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
type supplierRepository struct {
	pool *pgxpool.Pool
}

func NewSupplierRepository(pool *pgxpool.Pool) SupplierRepository {
	return &supplierRepository{pool: pool}
}
func (r *supplierRepository) Create(ctx context.Context, supplier model.SupplierDAO, address model.AddressDAO) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("create supplier: %w", err)
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, addAddressQuery, address.ID, address.Country, address.City, address.Street)
	if err != nil {
		return fmt.Errorf("create supplier: %w", err)
	}
	_, err = tx.Exec(ctx, createSupplierQuery, supplier.ID, supplier.Name, supplier.AddressID, supplier.PhoneNumber)
	if err != nil {
		return fmt.Errorf("create supplier: %w", err)

	}
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("create supplier: %w", err)
	}
	return nil
}
func (r *supplierRepository) GetByID(ctx context.Context, id uuid.UUID) (model.SupplierDAO, error) {
	rows, err := r.pool.Query(ctx, getSupplierByIDQuery, id)
	if err != nil {
		return model.SupplierDAO{}, fmt.Errorf("get supplier by id: %w", err)
	}
	supplier, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.SupplierDAO])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.SupplierDAO{}, fmt.Errorf("get supplier by id: %w", ErrNotFound)
		}
		return model.SupplierDAO{}, fmt.Errorf("get supplier by id: %w", err)
	}
	return supplier, nil
}
func (r *supplierRepository) GetAll(ctx context.Context) ([]model.SupplierDAO, error) {
	rows, err := r.pool.Query(ctx, getAllSuppliersQuery)
	if err != nil {
		return []model.SupplierDAO{}, fmt.Errorf("get all suppliers: %w", err)
	}
	suppliers, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.SupplierDAO])
	if err != nil {
		return []model.SupplierDAO{}, fmt.Errorf("get all suppliers: %w", err)
	}
	if suppliers == nil {
		return []model.SupplierDAO{}, nil
	}
	return suppliers, nil
}
func (r *supplierRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("delete supplier by id: %w", err)
	}
	defer tx.Rollback(ctx)
	var addressID uuid.UUID
	err = tx.QueryRow(ctx, deleteSupplierByIDQuery, id).Scan(&addressID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("delete supplier by id: %w", ErrNotFound)
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("delete supplier by id: %w", ErrInUse)
		}
		return fmt.Errorf("delete supplier by id: %w", err)
	}
	_, err = tx.Exec(ctx, deleteAddressByIDQuery, addressID)
	if err != nil {
		return fmt.Errorf("delete supplier by id: %w", err)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("delete supplier by id: %w", err)
	}
	return nil
}
