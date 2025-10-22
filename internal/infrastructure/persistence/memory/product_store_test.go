package memory

import (
	"NaimBiswas/pus/internal/domain/models"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProductStore_ConcurrencySafety(t *testing.T) {
	store := NewProductStore()
	productID := "test-concurrent"
	initialProduct := &models.Product{
		ProductID: productID,
		Price:     100.0,
		Stock:     50,
	}

	// Test concurrent writes
	t.Run("Concurrent writes should not cause race conditions", func(t *testing.T) {
		var wg sync.WaitGroup
		iterations := 100
		goroutines := 5

		// Initialize the product
		err := store.Upsert(initialProduct)
		require.NoError(t, err)

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for j := 0; j < iterations; j++ {
					product := &models.Product{
						ProductID: productID,
						Price:     float64(workerID*iterations + j),
						Stock:     workerID*iterations + j,
					}
					err := store.Upsert(product)
					assert.NoError(t, err)
				}
			}(i)
		}

		wg.Wait()

		// Verify the store is still consistent
		finalProduct, err := store.GetByID(productID)
		require.NoError(t, err)
		require.NotNil(t, finalProduct)
		assert.Equal(t, productID, finalProduct.ProductID)
	})

	t.Run("Concurrent read-write should not panic", func(t *testing.T) {
		var wg sync.WaitGroup
		readers := 3
		writers := 2

		// Initialize multiple products
		for i := 0; i < 5; i++ {
			product := &models.Product{
				ProductID: string(rune('A' + i)),
				Price:     float64(i * 10),
				Stock:     i * 5,
			}
			err := store.Upsert(product)
			require.NoError(t, err)
		}

		// Start readers
		for i := 0; i < readers; i++ {
			wg.Add(1)
			go func(readerID int) {
				defer wg.Done()
				for j := 0; j < 50; j++ {
					product, err := store.GetByID(string(rune('A' + (j % 5))))
					assert.NoError(t, err)
					if product != nil {
						assert.NotEmpty(t, product.ProductID)
					}
					time.Sleep(time.Microsecond)
				}
			}(i)
		}

		// Start writers
		for i := 0; i < writers; i++ {
			wg.Add(1)
			go func(writerID int) {
				defer wg.Done()
				for j := 0; j < 25; j++ {
					product := &models.Product{
						ProductID: string(rune('A' + (j % 5))),
						Price:     float64(writerID*100 + j),
						Stock:     writerID*50 + j,
					}
					err := store.Upsert(product)
					assert.NoError(t, err)
					time.Sleep(time.Microsecond)
				}
			}(i)
		}

		// Wait with timeout to prevent hanging
		done := make(chan bool)
		go func() {
			wg.Wait()
			done <- true
		}()

		select {
		case <-done:
			// Test completed successfully
			t.Log("Concurrent read-write test completed successfully")
		case <-time.After(5 * time.Second):
			t.Fatal("Test timed out - possible deadlock")
		}
	})

	t.Run("Multiple product creations should be thread-safe", func(t *testing.T) {
		var wg sync.WaitGroup
		productsCount := 20
		goroutines := 5

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for j := 0; j < productsCount; j++ {
					productID := string(rune('A'+(workerID%5))) + string(rune('0'+(j%10)))
					product := &models.Product{
						ProductID: productID,
						Price:     float64(workerID*100 + j),
						Stock:     workerID*50 + j,
					}
					err := store.Upsert(product)
					assert.NoError(t, err)

					// Immediately read back
					retrieved, err := store.GetByID(productID)
					assert.NoError(t, err)
					if retrieved != nil {
						assert.Equal(t, productID, retrieved.ProductID)
					}
				}
			}(i)
		}

		wg.Wait()

		// Verify all products were created
		for i := 0; i < goroutines; i++ {
			for j := 0; j < productsCount; j++ {
				productID := string(rune('A'+(i%5))) + string(rune('0'+(j%10)))
				product, err := store.GetByID(productID)
				assert.NoError(t, err)
				assert.NotNil(t, product, "Product %s should exist", productID)
				if product != nil {
					assert.Equal(t, productID, product.ProductID)
				}
			}
		}
	})
}

func TestProductStore_EdgeCases(t *testing.T) {
	store := NewProductStore()

	t.Run("Get non-existent product should return nil", func(t *testing.T) {
		product, err := store.GetByID("non-existent")
		assert.NoError(t, err)
		assert.Nil(t, product)
	})

	t.Run("Update existing product should work", func(t *testing.T) {
		product := &models.Product{
			ProductID: "update-test",
			Price:     100.0,
			Stock:     50,
		}

		// First insert
		err := store.Upsert(product)
		require.NoError(t, err)

		// Update
		updatedProduct := &models.Product{
			ProductID: "update-test",
			Price:     200.0,
			Stock:     25,
		}
		err = store.Upsert(updatedProduct)
		require.NoError(t, err)

		// Verify update
		retrieved, err := store.GetByID("update-test")
		require.NoError(t, err)
		require.NotNil(t, retrieved)
		assert.Equal(t, 200.0, retrieved.Price)
		assert.Equal(t, 25, retrieved.Stock)
	})
}