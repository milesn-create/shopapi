package model

import (
	"time"

	"github.com/google/uuid"
)

type ClientDAO struct {
	ID               uuid.UUID `db:"id"`
	Name             string    `db:"client_name"`
	Surname          string    `db:"client_surname"`
	Birthday         time.Time `db:"birthday"`
	Gender           string    `db:"gender"`
	RegistrationDate time.Time `db:"registration_date"`
	AddressID        uuid.UUID `db:"address_id"`
}
type ClientDTO struct {
	ID               string     `json:"id"`
	Name             string     `json:"client_name" validate:"required"`
	Surname          string     `json:"client_surname" validate:"required"`
	Birthday         string     `json:"birthday" validate:"required,datetime=2006-01-02"`
	Gender           string     `json:"gender" validate:"required,oneof=male female"`
	RegistrationDate time.Time  `json:"registration_date"`
	Address          AddressDTO `json:"address" validate:"required"`
}
