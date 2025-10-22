package main

import (
	"NaimBiswas/pus/internal/api/routes"
	"NaimBiswas/pus/internal/application/services"
	"NaimBiswas/pus/internal/domain/models"
	"NaimBiswas/pus/internal/infrastructure/persistence/memory"
	"NaimBiswas/pus/internal/infrastructure/worker"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type testLogger struct {
	t *testing.T
}

func (l *testLogger) Debug(msg string, keysAndValues ...interface{}) {
	l.t.Logf("DEBUG: "+msg, keysAndValues...)
}
func (l *testLogger) Info(msg string, keysAndValues ...interface{}) {
	l.t.Logf("INFO: "+msg, keysAndValues...)
}
func (l *testLogger) Warn(msg string, keysAndValues ...interface{}) {
	l.t.Logf("WARN: "+msg, keysAndValues...)
}
func (l *testLogger) Error(msg string, keysAndValues ...interface{}) {
	l.t.Logf("ERROR: "+msg, keysAndValues...)
}
func (l *testLogger) Fatal(msg string, keysAndValues ...interface{}) {
	l.t.Fatalf("FATAL: "+msg, keysAndValues...)
}

func setupTestServer(t *testing.T) (*httptest.Server, *memory.ProductStore) {
	store := memory.NewProductStore()
	queue := memory.NewEventQueue(100)
	logger := &testLogger{t: t}

	// Start worker pool
	workerPool := worker.NewPool(2,4, store, queue, logger)
	workerPool.Start()

	service := services.NewProductService(store, queue, logger)
	router := routes.NewRouter(service, logger)

	server := httptest.NewServer(router)
	
	t.Cleanup(func() {
		workerPool.Stop()
		server.Close()
	})

	return server, store
}

func TestIntegration(t *testing.T) {
	server, store := setupTestServer(t)
	client := server.Client()

	t.Run("Complete flow: event to product retrieval", func(t *testing.T) {
		// Send event
		event := models.ProductEvent{
			ProductID: "integration-test",
			Price:     39.99,
			Stock:     15,
		}

		jsonData, err := json.Marshal(event)
		require.NoError(t, err)

		resp, err := client.Post(server.URL+"/api/v1/events", "application/json", bytes.NewBuffer(jsonData))
		require.NoError(t, err)
		resp.Body.Close()
		assert.Equal(t, http.StatusAccepted, resp.StatusCode)

		// Wait for processing
		time.Sleep(100 * time.Millisecond)

		// Get the product
		resp, err = client.Get(server.URL + "/api/v1/products/integration-test")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)

		assert.Equal(t, true, response["success"])
		data := response["data"].(map[string]interface{})
		assert.Equal(t, "integration-test", data["product_id"])
		assert.Equal(t, 39.99, data["price"])
		assert.Equal(t, float64(15), data["stock"])
	})

	t.Run("Concurrent API requests with valid data", func(t *testing.T) {
		var wg sync.WaitGroup
		requestsPerGoroutine := 5
		goroutines := 3
		successCount := 0
		var successMutex sync.Mutex

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for j := 0; j < requestsPerGoroutine; j++ {
					// Ensure valid data with proper values
					event := models.ProductEvent{
						ProductID: "concurrent-api",
						Price:     float64(workerID*100 + j + 1), // Ensure positive price
						Stock:     workerID*50 + j + 1,           // Ensure positive stock
					}

					jsonData, err := json.Marshal(event)
					if err != nil {
						t.Logf("JSON marshal error: %v", err)
						continue
					}

					resp, err := client.Post(server.URL+"/api/v1/events", "application/json", bytes.NewBuffer(jsonData))
					if err != nil {
						t.Logf("Request error: %v", err)
						continue
					}
					resp.Body.Close()

					if resp.StatusCode == http.StatusAccepted {
						successMutex.Lock()
						successCount++
						successMutex.Unlock()
					} else {
						t.Logf("Unexpected status code: %d for worker %d, request %d", resp.StatusCode, workerID, j)
					}
				}
			}(i)
		}

		wg.Wait()
		time.Sleep(200 * time.Millisecond)

		// Check that we had successful requests
		assert.Greater(t, successCount, 0, "Should have at least some successful requests")
		
		// Check final state
		product, err := store.GetByID("concurrent-api")
		if err == nil && product != nil {
			t.Logf("Final product state after concurrent updates: %+v", product)
		}
	})

	t.Run("Health check endpoint", func(t *testing.T) {
		resp, err := client.Get(server.URL + "/health")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var response map[string]interface{}
		err = json.NewDecoder(resp.Body).Decode(&response)
		require.NoError(t, err)
		assert.Equal(t, "healthy", response["status"])
	})

	t.Run("Get non-existent product returns 404", func(t *testing.T) {
		resp, err := client.Get(server.URL + "/api/v1/products/non-existent")
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
	})

	t.Run("Invalid event returns 400", func(t *testing.T) {
		// Test with invalid event (missing required fields)
		invalidEvent := map[string]interface{}{
			"product_id": "test-invalid",
			// missing price and stock
		}

		jsonData, err := json.Marshal(invalidEvent)
		require.NoError(t, err)

		resp, err := client.Post(server.URL+"/api/v1/events", "application/json", bytes.NewBuffer(jsonData))
		require.NoError(t, err)
		defer resp.Body.Close()

		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
	})
}