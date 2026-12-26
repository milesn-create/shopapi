package repository

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrInUse             = errors.New("entity is in use")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidReference  = errors.New("referenced entity does not exist")
)
