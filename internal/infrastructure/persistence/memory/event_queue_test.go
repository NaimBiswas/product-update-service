package memory

import (
	"NaimBiswas/pus/internal/domain/models"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEventQueue_ConcurrencySafety(t *testing.T) {
	queue := NewEventQueue(100)

	t.Run("Concurrent enqueue should not cause race conditions", func(t *testing.T) {
		var wg sync.WaitGroup
		eventsPerGoroutine := 20
		goroutines := 5

		for i := 0; i < goroutines; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for j := 0; j < eventsPerGoroutine; j++ {
					event := models.ProductEvent{
						ProductID: string(rune('A' + workerID)),
						Price:     float64(workerID*100 + j),
						Stock:     workerID*50 + j,
					}
					err := queue.Enqueue(event)
					assert.NoError(t, err)
				}
			}(i)
		}

		wg.Wait()

		// Verify total events in queue
		totalEvents := goroutines * eventsPerGoroutine
		assert.Equal(t, totalEvents, queue.Size())
	})

	t.Run("Concurrent enqueue and dequeue should not panic", func(t *testing.T) {
		var wg sync.WaitGroup
		operations := 50

		// Enqueuers
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for j := 0; j < operations; j++ {
					event := models.ProductEvent{
						ProductID: "concurrent-" + string(rune('A'+workerID)),
						Price:     float64(workerID*100 + j),
						Stock:     workerID*50 + j,
					}
					_ = queue.Enqueue(event)
				}
			}(i)
		}

		// Dequeuers
		dequeuedCount := 0
		var dequeueMutex sync.Mutex
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				for j := 0; j < operations; j++ {
					event, err := queue.Dequeue()
					if err == nil {
						dequeueMutex.Lock()
						dequeuedCount++
						dequeueMutex.Unlock()
						assert.NotEmpty(t, event.ProductID)
					}
					time.Sleep(time.Microsecond)
				}
			}(i)
		}

		wg.Wait()

		t.Logf("Dequeued %d events successfully", dequeuedCount)
	})

	t.Run("Queue should handle full capacity correctly", func(t *testing.T) {
		smallQueue := NewEventQueue(5)

		// Fill the queue
		for i := 0; i < 5; i++ {
			event := models.ProductEvent{
				ProductID: "full-test",
				Price:     float64(i),
				Stock:     i,
			}
			err := smallQueue.Enqueue(event)
			require.NoError(t, err)
		}

		// Try to enqueue one more - should fail
		event := models.ProductEvent{
			ProductID: "should-fail",
			Price:     999.0,
			Stock:     999,
		}
		err := smallQueue.Enqueue(event)
		assert.Error(t, err)
		assert.Equal(t, "queue is full", err.Error())
	})

	t.Run("Dequeue from empty queue should return error", func(t *testing.T) {
		emptyQueue := NewEventQueue(10)
		event, err := emptyQueue.Dequeue()
		assert.Error(t, err)
		assert.Equal(t, "queue is empty", err.Error())
		assert.Equal(t, models.ProductEvent{}, event)
	})
}