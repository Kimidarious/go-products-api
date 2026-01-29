package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyName     = errors.New("product name cannot be empty")
	ErrInvalidPrice  = errors.New("price must be greater than zero")
	ErrInvalidStock  = errors.New("stock cannot be negative")
	ErrProductNotFound = errors.New("product not found")
)

type Product struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       float64   `json:"price"`
	Stock       int       `json:"stock"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateProductRequest struct {
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
}

type UpdateProductRequest struct {
	Name        *string  `json:"name,omitempty"`
	Description *string  `json:"description,omitempty"`
	Price       *float64 `json:"price,omitempty"`
	Stock       *int     `json:"stock,omitempty"`
}

func (r CreateProductRequest) Validate() error {
	if strings.TrimSpace(r.Name) == "" {
		return ErrEmptyName
	}

	if r.Price <= 0 {
		return ErrInvalidPrice
	}

	if r.Stock < 0 {
		return ErrInvalidStock
	}

	return nil
}

func (r UpdateProductRequest) Validate() error {
	if r.Name != nil && strings.TrimSpace(*r.Name) == "" {
		return ErrEmptyName
	}

	if r.Price != nil && *r.Price <= 0 {
		return ErrInvalidPrice
	}

	if r.Stock != nil && *r.Stock < 0 {
		return ErrInvalidStock
	}

	return nil
}