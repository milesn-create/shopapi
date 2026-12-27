package service

import "errors"

var (
	ErrNegativePrice     = errors.New("negative price")
	ErrInvalidAmount     = errors.New("invalid amount")
	ErrInvalidPagination = errors.New("invaid pagination")
)
