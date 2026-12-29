package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type ProductDAO struct {
	ID             uuid.UUID       `db:"id"`
	Name           string          `db:"name"`
	Category       string          `db:"category"`
	Price          decimal.Decimal `db:"price"`
	AvailableStock int             `db:"available_stock"`
	LastUpdateDate time.Time       `db:"last_update_date"`
	SupplierID     uuid.UUID       `db:"supplier_id"`
	ImageID        *uuid.UUID      `db:"image_id"`
}

type ProductDTO struct {
	ID             string          `json:"id"`
	Name           string          `json:"name" validate:"required"`
	Category       string          `json:"category" validate:"required"`
	Price          decimal.Decimal `json:"price" validate:"required"`
	AvailableStock int             `json:"available_stock" validate:"gte=0"`
	LastUpdateDate time.Time       `json:"last_update_date"`
	SupplierID     string          `json:"supplier_id" validate:"required,uuid"`
	ImageID        *string         `json:"image_id"`
}

type AmountDTO struct {
	Amount int `json:"amount" validate:"required,gt=0"`
}
