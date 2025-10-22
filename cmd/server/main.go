package main

import (
	"NaimBiswas/pus/internal/api/routes"
	"NaimBiswas/pus/internal/application/services"
	"NaimBiswas/pus/internal/config"
	"NaimBiswas/pus/internal/infrastructure/persistence/memory"
	"NaimBiswas/pus/internal/infrastructure/worker"
	"NaimBiswas/pus/pkg/logger"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// Initialize logger
	appLogger := logger.New()

	// Init config
	config.Init()

	// Initialize stores and queue
	productStore := memory.NewProductStore()
	eventQueue := memory.NewEventQueue(1000) // Buffer size

	// Initialize worker pool
	workerPool := worker.NewPool(config.AppConfig.NumberOfPools, config.AppConfig.QueSize, productStore, eventQueue, appLogger)
	workerPool.Start()

	// Initialize service
	productService := services.NewProductService(productStore, eventQueue, appLogger)

	// Setup routes
	router := routes.NewRouter(productService, appLogger)

	// Start server
	go func() {
		appLogger.Info("Starting server on :8080")
		if err := router.Run(":8080"); err != nil {
			appLogger.Fatal("Server failed to start: " + err.Error())
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	// Stop worker pool gracefully
	workerPool.Stop()

	appLogger.Info("Server stopped")
}