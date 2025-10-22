package services

import (
	ports "NaimBiswas/pus/internal/domain/interfaces"
	"NaimBiswas/pus/internal/domain/models"
	"NaimBiswas/pus/pkg/logger"
)

// ProductService implements the product service interface
type ProductService struct {
	store  ports.ProductRepository
	queue  ports.EventQueue
	logger logger.Logger
}

// NewProductService creates a new product service
func NewProductService(store ports.ProductRepository, queue ports.EventQueue, logger logger.Logger) *ProductService {
	return &ProductService{
		store:  store,
		queue:  queue,
		logger: logger,
	}
}

// ProcessEvent enqueues a product event for processing
func (s *ProductService) ProcessEvent(event models.ProductEvent) error {
	if err := s.queue.Enqueue(event); err != nil {
		s.logger.Error("Failed to enqueue event", "product_id", event.ProductID, "error", err)
		return err
	}
	
	s.logger.Info("Event enqueued successfully", "product_id", event.ProductID)
	return nil
}

// GetProduct retrieves a product by ID
func (s *ProductService) GetProduct(productID string) (*models.Product, error) {
	product, err := s.store.GetByID(productID)
	if err != nil {
		s.logger.Error("Failed to get product", "product_id", productID, "error", err)
		return nil, err
	}
	
	if product == nil {
		return nil, nil
	}
	
	return product, nil
}