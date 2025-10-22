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
	Debug(msg string, keysAndValues ...interface{})
	Info(msg string, keysAndValues ...interface{})
	Warn(msg string, keysAndValues ...interface{})
	Error(msg string, keysAndValues ...interface{})
	Fatal(msg string, keysAndValues ...interface{})
}
