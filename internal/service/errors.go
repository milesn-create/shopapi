package service

import "errors"

var (
	ErrNegativePrice     = errors.New("negative price")
	ErrInvalidAmount     = errors.New("invalid amount")
	ErrInvalidPagination = errors.New("invalid pagination")
	ErrEmptyImage        = errors.New("empty image")
)
