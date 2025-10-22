package models

// Product represents the current state of a product
type Product struct {
	ProductID string  `json:"product_id"`
	Price     float64 `json:"price"`
	Stock     int     `json:"stock"`
}

// ProductEvent represents an update event for a product
type ProductEvent struct {
	ProductID string  `json:"product_id" binding:"required"`
	Price     float64 `json:"price" binding:"required,min=0"`
	Stock     int     `json:"stock" binding:"required,min=0"`
}