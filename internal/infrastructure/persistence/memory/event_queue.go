package memory

import (
	"errors"
	"sync"

	"NaimBiswas/pus/internal/domain/models"
)

// EventQueue is a thread-safe in-memory queue for product events
type EventQueue struct {
	mu    sync.Mutex
	queue chan models.ProductEvent
}

// NewEventQueue creates a new EventQueue with specified buffer size
func NewEventQueue(bufferSize int) *EventQueue {
	return &EventQueue{
		queue: make(chan models.ProductEvent, bufferSize),
	}
}

// Enqueue adds an event to the queue
func (q *EventQueue) Enqueue(event models.ProductEvent) error {
	q.mu.Lock()
	defer q.mu.Unlock()
	
	select {
	case q.queue <- event:
		return nil
	default:
		return ErrQueueFull
	}
}

// Dequeue removes and returns an event from the queue
func (q *EventQueue) Dequeue() (models.ProductEvent, error) {
	select {
	case event := <-q.queue:
		return event, nil
	default:
		return models.ProductEvent{}, ErrQueueEmpty
	}
}

// IsEmpty checks if the queue is empty
func (q *EventQueue) IsEmpty() bool {
	return len(q.queue) == 0
}

// Size returns the current size of the queue
func (q *EventQueue) Size() int {
	return len(q.queue)
}

// Queue errors
var (
	ErrQueueFull  = errors.New("queue is full")
	ErrQueueEmpty = errors.New("queue is empty")
)