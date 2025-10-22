package services

import (
	"NaimBiswas/pus/internal/domain/models"
	"NaimBiswas/pus/internal/infrastructure/persistence/memory"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockLogger struct{}

func (m *mockLogger) Debug(msg string, keysAndValues ...interface{}) {}
func (m *mockLogger) Info(msg string, keysAndValues ...interface{})  {}
func (m *mockLogger) Warn(msg string, keysAndValues ...interface{})  {}
func (m *mockLogger) Error(msg string, keysAndValues ...interface{}) {}
func (m *mockLogger) Fatal(msg string, keysAndValues ...interface{}) {}

func TestProductService(t *testing.T) {
	store := memory.NewProductStore()
	queue := memory.NewEventQueue(10)
	logger := &mockLogger{}
	service := NewProductService(store, queue, logger)

	t.Run("ProcessEvent should enqueue event successfully", func(t *testing.T) {
		event := models.ProductEvent{
			ProductID: "test123",
			Price:     99.99,
			Stock:     50,
		}

		err := service.ProcessEvent(event)
		assert.NoError(t, err)
		assert.Equal(t, 1, queue.Size())
	})

	t.Run("GetProduct should return nil for non-existent product", func(t *testing.T) {
		product, err := service.GetProduct("nonexistent")
		assert.NoError(t, err)
		assert.Nil(t, product)
	})

	t.Run("GetProduct should return existing product", func(t *testing.T) {
		// First create a product directly in store
		product := &models.Product{
			ProductID: "existing-product",
			Price:     49.99,
			Stock:     100,
		}
		err := store.Upsert(product)
		require.NoError(t, err)

		// Now get the product
		retrieved, err := service.GetProduct("existing-product")
		assert.NoError(t, err)
		assert.NotNil(t, retrieved)
		assert.Equal(t, "existing-product", retrieved.ProductID)
		assert.Equal(t, 49.99, retrieved.Price)
		assert.Equal(t, 100, retrieved.Stock)
	})

	t.Run("ProcessEvent should return error when queue is full", func(t *testing.T) {
		smallQueue := memory.NewEventQueue(1) // Very small queue
		serviceWithSmallQueue := NewProductService(store, smallQueue, logger)

		// Fill the queue
		event1 := models.ProductEvent{
			ProductID: "test1",
			Price:     10.0,
			Stock:     5,
		}
		err := serviceWithSmallQueue.ProcessEvent(event1)
		assert.NoError(t, err)

		// Try to add another event - should fail
		event2 := models.ProductEvent{
			ProductID: "test2",
			Price:     20.0,
			Stock:     10,
		}
		err = serviceWithSmallQueue.ProcessEvent(event2)
		assert.Error(t, err)
	})
}