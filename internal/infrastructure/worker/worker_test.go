package worker

import (
	"NaimBiswas/pus/internal/domain/models"
	"NaimBiswas/pus/internal/infrastructure/persistence/memory"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockLogger struct {
	t *testing.T
}

func (m *mockLogger) Debug(msg string, keysAndValues ...interface{}) {
	m.t.Log(append([]interface{}{msg}, keysAndValues...)...)
}

func (m *mockLogger) Info(msg string, keysAndValues ...interface{}) {
	m.t.Log(append([]interface{}{msg}, keysAndValues...)...)
}

func (m *mockLogger) Warn(msg string, keysAndValues ...interface{}) {
	m.t.Log(append([]interface{}{msg}, keysAndValues...)...)
}

func (m *mockLogger) Error(msg string, keysAndValues ...interface{}) {
	m.t.Log(append([]interface{}{msg}, keysAndValues...)...)
}

func (m *mockLogger) Fatal(msg string, keysAndValues ...interface{}) {
	m.t.Fatal(append([]interface{}{msg}, keysAndValues...)...)
}

func TestWorkerPool_Concurrency(t *testing.T) {
	store := memory.NewProductStore()
	queue := memory.NewEventQueue(50)
	logger := &mockLogger{t: t}

	t.Run("Worker pool should process events concurrently", func(t *testing.T) {
		workerPool := NewPool(1,2, store, queue, logger)
		workerPool.Start()
		defer workerPool.Stop()

		// Enqueue multiple events
		eventsCount := 10
		for i := 0; i < eventsCount; i++ {
			event := models.ProductEvent{
				ProductID: "concurrent-worker",
				Price:     float64(i),
				Stock:     i * 2,
			}
			err := queue.Enqueue(event)
			require.NoError(t, err)
		}

		// Wait for processing
		time.Sleep(100 * time.Millisecond)

		// Verify events were processed
		product, err := store.GetByID("concurrent-worker")
		require.NoError(t, err)
		require.NotNil(t, product)
		// Should have the last event's values
		assert.Equal(t, float64(eventsCount-1), product.Price)
		assert.Equal(t, (eventsCount-1)*2, product.Stock)
	})

	t.Run("Multiple workers should handle load", func(t *testing.T) {
		workerPool := NewPool(1,3, store, queue, logger)
		workerPool.Start()
		defer workerPool.Stop()

		var wg sync.WaitGroup
		eventsPerProduct := 5
		products := 3

		// Create events for multiple products
		for i := 0; i < products; i++ {
			wg.Add(1)
			go func(productNum int) {
				defer wg.Done()
				productID := string(rune('A' + productNum))
				for j := 0; j < eventsPerProduct; j++ {
					event := models.ProductEvent{
						ProductID: productID,
						Price:     float64(productNum*100 + j),
						Stock:     productNum*50 + j,
					}
					_ = queue.Enqueue(event)
				}
			}(i)
		}

		wg.Wait()

		// Wait for processing
		time.Sleep(200 * time.Millisecond)

		// Verify all products were processed
		for i := 0; i < products; i++ {
			productID := string(rune('A' + i))
			product, err := store.GetByID(productID)
			assert.NoError(t, err)
			assert.NotNil(t, product, "Product %s should exist", productID)
			if product != nil {
				assert.Equal(t, productID, product.ProductID)
			}
		}
	})
}