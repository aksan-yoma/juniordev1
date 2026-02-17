package entity

import "errors"

var (
	ErrProductNotFound    = errors.New("product not found")
	ErrInvalidProductName = errors.New("product name cannot be empty")
	ErrInvalidPrice       = errors.New("price must be greater than zero")
	ErrInvalidStock       = errors.New("stock cannot be negative")
	ErrInvalidProductID   = errors.New("invalid product ID")
)
