package worker

import (
	"NaimBiswas/pus/internal/domain/interfaces"
	"NaimBiswas/pus/internal/domain/models"
	"NaimBiswas/pus/pkg/logger"
)

// Worker processes product events
type Worker struct {
	workerPool chan chan models.ProductEvent
	jobChannel chan models.ProductEvent
	store      interfaces.ProductRepository
	logger     logger.Logger
	quit       chan bool
}

// NewWorker creates a new worker
func NewWorker(workerPool chan chan models.ProductEvent, store interfaces.ProductRepository, logger logger.Logger) *Worker {
	return &Worker{
		workerPool: workerPool,
		jobChannel: make(chan models.ProductEvent),
		store:      store,
		logger:     logger,
		quit:       make(chan bool),
	}
}

// Start begins processing jobs
func (w *Worker) Start() {
	go func() {
		for {
			w.workerPool <- w.jobChannel
			
			select {
			case job := <-w.jobChannel:
				w.processJob(job)
			case <-w.quit:
				return
			}
		}
	}()
}

// processJob handles a single product event
func (w *Worker) processJob(event models.ProductEvent) {
	product := &models.Product{
		ProductID: event.ProductID,
		Price:     event.Price,
		Stock:     event.Stock,
	}
	
	if err := w.store.Upsert(product); err != nil {
		w.logger.Error("Failed to update product", "product_id", event.ProductID, "error", err)
	} else {
		w.logger.Info("Product updated successfully", "product_id", event.ProductID)
	}
}

// Stop stops the worker
func (w *Worker) Stop() {
	go func() {
		w.quit <- true
	}()
}