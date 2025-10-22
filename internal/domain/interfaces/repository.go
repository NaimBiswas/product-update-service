package interfaces

import "NaimBiswas/pus/internal/domain/models"

// ProductRepository defines the interface for product data access
type ProductRepository interface {
	Upsert(product *models.Product) error
	GetByID(productID string) (*models.Product, error)
	Exists(productID string) bool
}

// EventQueue defines the interface for event queue operations
type EventQueue interface {
	Enqueue(event models.ProductEvent) error
	Dequeue() (models.ProductEvent, error)
	IsEmpty() bool
	Size() int
}

// Logger defines the interface for application logging
type Logger interface {
	Println(v ...interface{})
	Printf(format string, v ...interface{})
	Fatal(v ...interface{})
	Fatalf(format string, v ...interface{})
}
