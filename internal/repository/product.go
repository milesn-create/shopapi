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
	createProductQuery = `INSERT INTO product(id, name, category, price, available_stock, last_update_date, supplier_id, image_id) 
						  VALUES($1,$2,$3,$4,$5,$6,$7,$8)`
	getProductByIDQuery = `SELECT id, name, category, price, available_stock, last_update_date, supplier_id, image_id
							FROM product
							WHERE id =$1`
	getAvailableProductQuery = `SELECT id, name, category, price, available_stock, last_update_date, supplier_id, image_id
							FROM product
							WHERE available_stock > 0`
	decreaseProductsStockQuery = `UPDATE product 
						  SET available_stock = available_stock - $2, last_update_date = now()
						  WHERE  id = $1`
	deleteProductByIDQuery = `DELETE FROM product WHERE id =$1`
)

type ProductRepository interface {
	Create(ctx context.Context, product model.ProductDAO) error
	GetByID(ctx context.Context, id uuid.UUID) (model.ProductDAO, error)
	GetAvailable(ctx context.Context) ([]model.ProductDAO, error)
	DecreaseStock(ctx context.Context, id uuid.UUID, amount int) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
type productRepository struct {
	pool *pgxpool.Pool
}

func NewProductRepository(pool *pgxpool.Pool) ProductRepository {
	return &productRepository{pool: pool}
}
func (r *productRepository) Create(ctx context.Context, product model.ProductDAO) error {
	_, err := r.pool.Exec(ctx, createProductQuery, product.ID, product.Name, product.Category, product.Price, product.AvailableStock, product.LastUpdateDate, product.SupplierID, product.ImageID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("create product: %w", ErrInvalidReference)
		}
		return fmt.Errorf("create product: %w", err)
	}
	return nil
}
func (r *productRepository) GetByID(ctx context.Context, id uuid.UUID) (model.ProductDAO, error) {
	rows, err := r.pool.Query(ctx, getProductByIDQuery, id)
	if err != nil {
		return model.ProductDAO{}, fmt.Errorf("get product by id: %w", err)
	}
	product, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.ProductDAO])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ProductDAO{}, fmt.Errorf("get product by id: %w", ErrNotFound)
		}
		return model.ProductDAO{}, fmt.Errorf("get product by id: %w", err)
	}
	return product, nil
}
func (r *productRepository) GetAvailable(ctx context.Context) ([]model.ProductDAO, error) {
	rows, err := r.pool.Query(ctx, getAvailableProductQuery)
	if err != nil {
		return []model.ProductDAO{}, fmt.Errorf("get available product: %w", err)
	}
	products, err := pgx.CollectRows(rows, pgx.RowToStructByName[model.ProductDAO])
	if err != nil {
		return []model.ProductDAO{}, fmt.Errorf("get available product: %w", err)
	}
	if products == nil {
		return []model.ProductDAO{}, nil
	}
	return products, nil
}
func (r *productRepository) DecreaseStock(ctx context.Context, id uuid.UUID, amount int) error {
	tag, err := r.pool.Exec(ctx, decreaseProductsStockQuery, id, amount)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23514" {
			return fmt.Errorf("decrease stock: %w", ErrInsufficientStock)
		}
		return fmt.Errorf("decrease stock: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("decrease stock: %w", ErrNotFound)
	}
	return nil
}
func (r *productRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteProductByIDQuery, id)
	if err != nil {
		return fmt.Errorf("delete product by id: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("delete product by id: %w", ErrNotFound)
	}
	return nil
}
