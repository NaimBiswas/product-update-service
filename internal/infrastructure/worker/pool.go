package worker

import (
	"sync"

	ports "NaimBiswas/pus/internal/domain/interfaces"
	"NaimBiswas/pus/internal/domain/models"
	"NaimBiswas/pus/pkg/logger"
)

// Pool manages a pool of workers
type Pool struct {
	workers    []*Worker
	jobQueue   chan models.ProductEvent
	workerPool chan chan models.ProductEvent
	maxWorkers int
	store      ports.ProductRepository
	queue      ports.EventQueue
	logger     logger.Logger
	wg         sync.WaitGroup
	quit       chan bool
}

// NewPool creates a new worker pool
func NewPool(maxWorkers, queueSize int, store ports.ProductRepository, queue ports.EventQueue, logger logger.Logger) *Pool {
	return &Pool{
		workers:    make([]*Worker, 0, maxWorkers),
		jobQueue:   make(chan models.ProductEvent, queueSize),
		workerPool: make(chan chan models.ProductEvent, maxWorkers),
		maxWorkers: maxWorkers,
		store:      store,
		queue:      queue,
		logger:     logger,
		quit:       make(chan bool),
	}
}

// Start initializes and starts the worker pool
func (p *Pool) Start() {
	for i := 0; i < p.maxWorkers; i++ {
		worker := NewWorker(p.workerPool, p.store, p.logger)
		worker.Start()
		p.workers = append(p.workers, worker)
	}

	go p.dispatch()
	go p.processQueue()
}

// dispatch distributes jobs to available workers
func (p *Pool) dispatch() {
	for {
		select {
		case job := <-p.jobQueue:
			go func(job models.ProductEvent) {
				workerJobQueue := <-p.workerPool
				workerJobQueue <- job
			}(job)
		case <-p.quit:
			return
		}
	}
}

// processQueue continuously processes events from the queue
func (p *Pool) processQueue() {
	for {
		select {
		case <-p.quit:
			return
		default:
			event, err := p.queue.Dequeue()
			if err == nil {
				p.jobQueue <- event
			}
		}
	}
}

// Stop gracefully stops the worker pool
func (p *Pool) Stop() {
	close(p.quit)
	
	for _, worker := range p.workers {
		worker.Stop()
	}
	
	p.wg.Wait()
}