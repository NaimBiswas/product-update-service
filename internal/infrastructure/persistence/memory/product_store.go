package memory

import (
	"sync"

	"NaimBiswas/pus/internal/domain/models"
)

// ProductStore is a thread-safe in-memory store for products
type ProductStore struct {
	mu       sync.RWMutex
	products map[string]*models.Product
}

// NewProductStore creates a new ProductStore
func NewProductStore() *ProductStore {
	return &ProductStore{
		products: make(map[string]*models.Product),
	}
}

// Upsert updates or creates a product
func (s *ProductStore) Upsert(product *models.Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.products[product.ProductID] = &models.Product{
		ProductID: product.ProductID,
		Price:     product.Price,
		Stock:     product.Stock,
	}
	return nil
}

// GetByID retrieves a product by ID
func (s *ProductStore) GetByID(productID string) (*models.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	product, exists := s.products[productID]
	if !exists {
		return nil, nil
	}
	
	// Return a copy to avoid race conditions
	return &models.Product{
		ProductID: product.ProductID,
		Price:     product.Price,
		Stock:     product.Stock,
	}, nil
}

// Exists checks if a product exists
func (s *ProductStore) Exists(productID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	_, exists := s.products[productID]
	return exists
}