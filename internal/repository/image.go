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
	createImageQuery = `INSERT INTO images(id, image)
						VALUES($1,$2)`
	getImageByIDQuery        = `SELECT id, image FROM images WHERE id = $1`
	getImageByProductIDQuery = `SELECT images.id , images.image
						   	    FROM images 
						   	    JOIN product 
						   	    ON images.id = product.image_id
						   	    WHERE product.id = $1`
	updateImageQuery     = `UPDATE images SET image = $1 WHERE id = $2`
	deleteImageByIDQuery = `DELETE FROM images WHERE id = $1`
	setProductImageQuery = `UPDATE product SET image_id = $1 WHERE id = $2`
)

type ImageRepository interface {
	Create(ctx context.Context, image model.ImageDAO, productID uuid.UUID) error
	GetByID(ctx context.Context, id uuid.UUID) (model.ImageDAO, error)
	GetByProductID(ctx context.Context, productID uuid.UUID) (model.ImageDAO, error)
	Update(ctx context.Context, image model.ImageDAO) error
	DeleteByID(ctx context.Context, id uuid.UUID) error
}
type imageRepository struct {
	pool *pgxpool.Pool
}

func NewImageRepository(pool *pgxpool.Pool) ImageRepository {
	return &imageRepository{pool: pool}
}
func (r *imageRepository) Create(ctx context.Context, image model.ImageDAO, productID uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("create image: %w", err)
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx, createImageQuery, image.ID, image.Data)
	if err != nil {
		return fmt.Errorf("create image: %w", err)
	}
	tag, err := tx.Exec(ctx, setProductImageQuery, image.ID, productID)
	if err != nil {
		return fmt.Errorf("create image: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("create image: %w", ErrNotFound)
	}
	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("create image: %w", err)
	}
	return nil
}
func (r *imageRepository) GetByID(ctx context.Context, id uuid.UUID) (model.ImageDAO, error) {
	rows, err := r.pool.Query(ctx, getImageByIDQuery, id)
	if err != nil {
		return model.ImageDAO{}, fmt.Errorf("get image by id: %w", err)
	}
	image, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.ImageDAO])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ImageDAO{}, fmt.Errorf("get image by id: %w", ErrNotFound)
		}
		return model.ImageDAO{}, fmt.Errorf("get image by id: %w", err)
	}
	return image, nil
}
func (r *imageRepository) GetByProductID(ctx context.Context, productID uuid.UUID) (model.ImageDAO, error) {
	rows, err := r.pool.Query(ctx, getImageByProductIDQuery, productID)
	if err != nil {
		return model.ImageDAO{}, fmt.Errorf("get image by product id: %w", err)
	}
	image, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[model.ImageDAO])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.ImageDAO{}, fmt.Errorf("get image by product id: %w", ErrNotFound)
		}
		return model.ImageDAO{}, fmt.Errorf("get image by product id: %w", err)
	}
	return image, nil
}
func (r *imageRepository) Update(ctx context.Context, image model.ImageDAO) error {
	tag, err := r.pool.Exec(ctx, updateImageQuery, image.Data, image.ID)
	if err != nil {
		return fmt.Errorf("update image: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("update image: %w", ErrNotFound)
	}
	return nil
}
func (r *imageRepository) DeleteByID(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, deleteImageByIDQuery, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return fmt.Errorf("delete image by id: %w", ErrInUse)
		}
		return fmt.Errorf("delete image by id: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("delete image by id: %w", ErrNotFound)
	}
	return nil
}
