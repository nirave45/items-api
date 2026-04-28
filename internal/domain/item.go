package domain

import (
	"errors"
	"time"
)

// Item is the core domain entity.
type Item struct {
	ID          string    `db:"id"          json:"id"`
	Name        string    `db:"name"        json:"name"`
	Description string    `db:"description" json:"description"`
	Quantity    int       `db:"quantity"    json:"quantity"`
	Price       float64   `db:"price"       json:"price"`
	CreatedAt   time.Time `db:"created_at"  json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"  json:"updated_at"`
}

// CreateItemRequest is the payload for POST /items.
type CreateItemRequest struct {
	Name        string  `json:"name"        binding:"required,min=1,max=255"`
	Description string  `json:"description" binding:"max=1000"`
	Quantity    int     `json:"quantity"    binding:"required,min=0"`
	Price       float64 `json:"price"       binding:"required,min=0"`
}

// UpdateItemRequest is the payload for PUT /items/:id.
type UpdateItemRequest struct {
	Name        string  `json:"name"        binding:"omitempty,min=1,max=255"`
	Description string  `json:"description" binding:"omitempty,max=1000"`
	Quantity    int     `json:"quantity"    binding:"omitempty,min=0"`
	Price       float64 `json:"price"       binding:"omitempty,min=0"`
}

// Sentinel errors — used across layers.
var (
	ErrNotFound   = errors.New("item not found")
	ErrBadRequest = errors.New("invalid request data")
)
