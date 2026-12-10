package model

import "github.com/google/uuid"

type AddressDAO struct {
	ID      uuid.UUID `db:"id"`
	Country string    `db:"country"`
	City    string    `db:"city"`
	Street  string    `db:"street"`
}
type AddressDTO struct {
	ID      string `json:"id"`
	Country string `json:"country" validate:"required"`
	City    string `json:"city" validate:"required"`
	Street  string `json:"street" validate:"required"`
}
