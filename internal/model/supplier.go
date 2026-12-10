package model

import "github.com/google/uuid"

type SupplierDAO struct {
	ID          uuid.UUID `db:"id"`
	Name        string    `db:"name"`
	AddressID   uuid.UUID `db:"address_id"`
	PhoneNumber string    `db:"phone_number"`
}
type SupplierDTO struct {
	ID          string     `json:"id"`
	Name        string     `json:"name" validate:"required"`
	Address     AddressDTO `json:"address" validate:"required"`
	PhoneNumber string     `json:"phone_number" validate:"required"`
}
