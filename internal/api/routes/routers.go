package routes

import (
	"NaimBiswas/pus/internal/api/handlers"
	"NaimBiswas/pus/internal/api/middleware"
	ports "NaimBiswas/pus/internal/domain/interfaces"
	"NaimBiswas/pus/pkg/logger"

	"github.com/gin-gonic/gin"
)

// NewRouter sets up the application routes
func NewRouter(service ports.ProductService, log logger.Logger) *gin.Engine {
	router := gin.New()
	
	// Middleware
	router.Use(middleware.Recovery(log))
	router.Use(middleware.Logger(log))
	router.Use(gin.Recovery())

	// Initialize handlers
	eventsHandler := handlers.NewEventsHandler(service, log)
	productsHandler := handlers.NewProductsHandler(service, log)

	// API routes
	api := router.Group("/api/v1")
	{
		api.POST("/events", eventsHandler.CreateEvent)
		api.GET("/products/:id", productsHandler.GetProduct)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	return router
}