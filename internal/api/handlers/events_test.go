package handlers

import (
	"NaimBiswas/pus/internal/domain/models"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockProductServiceEvents struct {
	processEventErr error
	getProductErr   error
	lastEvent       models.ProductEvent
	productToReturn *models.Product
}

func (m *mockProductServiceEvents) ProcessEvent(event models.ProductEvent) error {
	m.lastEvent = event
	return m.processEventErr
}

func (m *mockProductServiceEvents) GetProduct(productID string) (*models.Product, error) {
	return m.productToReturn, m.getProductErr
}

type mockLoggerEvents struct{}

func (m *mockLoggerEvents) Fatal(msg string, keysAndValues ...interface{}) {}

func (m *mockLoggerEvents) Debug(msg string, keysAndValues ...interface{}) {}
func (m *mockLoggerEvents) Info(msg string, keysAndValues ...interface{})  {}
func (m *mockLoggerEvents) Warn(msg string, keysAndValues ...interface{})  {}
func (m *mockLoggerEvents) Error(msg string, keysAndValues ...interface{}) {}

func TestEventsHandler_CreateEvent(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Should accept valid event", func(t *testing.T) {
		mockService := &mockProductService{}
		logger := &mockLoggerEvents{}
		handler := NewEventsHandler(mockService, logger)

		event := models.ProductEvent{
			ProductID: "test-123",
			Price:     29.99,
			Stock:     25,
		}

		jsonData, err := json.Marshal(event)
		require.NoError(t, err)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/events", bytes.NewBuffer(jsonData))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.CreateEvent(c)

		assert.Equal(t, http.StatusAccepted, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, true, response["success"])
		assert.Equal(t, "test-123", mockService.lastEvent.ProductID)
		assert.Equal(t, 29.99, mockService.lastEvent.Price)
		assert.Equal(t, 25, mockService.lastEvent.Stock)
	})

	t.Run("Should reject invalid JSON", func(t *testing.T) {
		mockService := &mockProductService{}
		logger := &mockLoggerEvents{}
		handler := NewEventsHandler(mockService, logger)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/events", bytes.NewBufferString("invalid json"))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.CreateEvent(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, false, response["success"])
	})

	t.Run("Should handle service errors", func(t *testing.T) {
		mockService := &mockProductService{
			processEventErr: assert.AnError,
		}
		logger := &mockLoggerEvents{}
		handler := NewEventsHandler(mockService, logger)

		event := models.ProductEvent{
			ProductID: "test-123",
			Price:     29.99,
			Stock:     25,
		}

		jsonData, err := json.Marshal(event)
		require.NoError(t, err)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/events", bytes.NewBuffer(jsonData))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.CreateEvent(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		
		var response map[string]interface{}
		err = json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, false, response["success"])
	})

	t.Run("Should reject events with missing required fields", func(t *testing.T) {
		mockService := &mockProductService{}
		logger := &mockLoggerEvents{}
		handler := NewEventsHandler(mockService, logger)

		// Event missing required fields
		invalidEvent := map[string]interface{}{
			"price": 29.99,
			// missing product_id and stock
		}

		jsonData, err := json.Marshal(invalidEvent)
		require.NoError(t, err)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/events", bytes.NewBuffer(jsonData))
		c.Request.Header.Set("Content-Type", "application/json")

		handler.CreateEvent(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}