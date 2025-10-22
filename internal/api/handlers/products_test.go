package handlers

import (
	"NaimBiswas/pus/internal/domain/models"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockProductService struct {
	processEventErr error
	getProductErr   error
	lastEvent       models.ProductEvent
	productToReturn *models.Product
}

func (m *mockProductService) ProcessEvent(event models.ProductEvent) error {
	m.lastEvent = event
	return m.processEventErr
}

func (m *mockProductService) GetProduct(productID string) (*models.Product, error) {
	return m.productToReturn, m.getProductErr
}

type mockLogger struct{}

func (m *mockLogger) Fatal(msg string, keysAndValues ...interface{}) {}

func (m *mockLogger) Debug(msg string, keysAndValues ...interface{}) {}
func (m *mockLogger) Info(msg string, keysAndValues ...interface{})  {}
func (m *mockLogger) Warn(msg string, keysAndValues ...interface{})  {}
func (m *mockLogger) Error(msg string, keysAndValues ...interface{}) {}

func TestProductsHandler_GetProduct(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Should return product when it exists", func(t *testing.T) {
		expectedProduct := &models.Product{
			ProductID: "test-123",
			Price:     49.99,
			Stock:     100,
		}
		mockService := &mockProductService{
			productToReturn: expectedProduct,
		}
		logger := &mockLogger{}
		handler := NewProductsHandler(mockService, logger)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/products/test-123", nil)
		c.Params = gin.Params{gin.Param{Key: "id", Value: "test-123"}}

		handler.GetProduct(c)

		assert.Equal(t, http.StatusOK, w.Code)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, true, response["success"])
		
		data := response["data"].(map[string]interface{})
		assert.Equal(t, "test-123", data["product_id"])
		assert.Equal(t, 49.99, data["price"])
		assert.Equal(t, float64(100), data["stock"])
	})

	t.Run("Should return 404 when product does not exist", func(t *testing.T) {
		mockService := &mockProductService{
			productToReturn: nil, // Product not found
		}
		logger := &mockLogger{}
		handler := NewProductsHandler(mockService, logger)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/products/non-existent", nil)
		c.Params = gin.Params{gin.Param{Key: "id", Value: "non-existent"}}

		handler.GetProduct(c)

		assert.Equal(t, http.StatusNotFound, w.Code)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, false, response["success"])
	})

	t.Run("Should return 400 when product ID is empty", func(t *testing.T) {
		mockService := &mockProductService{}
		logger := &mockLogger{}
		handler := NewProductsHandler(mockService, logger)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/products/", nil)
		c.Params = gin.Params{} // No ID parameter

		handler.GetProduct(c)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("Should handle service errors", func(t *testing.T) {
		mockService := &mockProductService{
			getProductErr: assert.AnError,
		}
		logger := &mockLogger{}
		handler := NewProductsHandler(mockService, logger)

		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("GET", "/products/test-123", nil)
		c.Params = gin.Params{gin.Param{Key: "id", Value: "test-123"}}

		handler.GetProduct(c)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
		
		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, false, response["success"])
	})
}