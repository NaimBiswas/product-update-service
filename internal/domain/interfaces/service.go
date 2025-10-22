package interfaces

import "NaimBiswas/pus/internal/domain/models"

// ProductService defines the business logic for product operations
type ProductService interface {
	ProcessEvent(event models.ProductEvent) error
	GetProduct(productID string) (*models.Product, error)
}