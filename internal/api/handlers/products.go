package handlers

import (
	"net/http"

	"NaimBiswas/pus/internal/api/responses"
	"NaimBiswas/pus/internal/domain/interfaces"

	"NaimBiswas/pus/pkg/logger"

	"github.com/gin-gonic/gin"
)

// ProductsHandler handles product-related requests
type ProductsHandler struct {
	service interfaces.ProductService
	logger  logger.Logger
}

// NewProductsHandler creates a new products handler
func NewProductsHandler(service interfaces.ProductService, logger logger.Logger) *ProductsHandler {
	return &ProductsHandler{
		service: service,
		logger:  logger,
	}
}

// GetProduct handles GET /products/:id
func (h *ProductsHandler) GetProduct(c *gin.Context) {
	productID := c.Param("id")
	
	if productID == "" {
		responses.Error(c, http.StatusBadRequest, "Product ID is required")
		return
	}

	product, err := h.service.GetProduct(productID)
	if err != nil {
		h.logger.Error("Failed to get product", "product_id", productID, "error", err)
		responses.Error(c, http.StatusInternalServerError, "Failed to retrieve product")
		return
	}

	if product == nil {
		responses.Error(c, http.StatusNotFound, "Product not found")
		return
	}

	responses.Success(c, http.StatusOK, "Product retrieved successfully", product)
}