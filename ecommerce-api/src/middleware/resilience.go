package middleware

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sony/gobreaker"
)
type WorkerPool struct {
	name       string
	maxWorkers int
	semaphore  chan struct{}
}

func NewWorkerPool(name string, maxWorkers int) *WorkerPool {
	log.Printf("[BULKHEAD] Creating worker pool '%s' with %d max workers", name, maxWorkers)
	return &WorkerPool{
		name:       name,
		maxWorkers: maxWorkers,
		semaphore:  make(chan struct{}, maxWorkers),
	}
}

func (wp *WorkerPool) Acquire() bool {
	select {
	case wp.semaphore <- struct{}{}:
		return true
	default:
		log.Printf("[BULKHEAD] Worker pool '%s' EXHAUSTED (%d/%d busy)", 
			wp.name, wp.maxWorkers, wp.maxWorkers)
		return false
	}
}

func (wp *WorkerPool) Release() {
	<-wp.semaphore
}

func (wp *WorkerPool) CurrentLoad() int {
	return len(wp.semaphore)
}

var searchWorkerPool = NewWorkerPool("SearchPool", 5)

func BulkheadMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !searchWorkerPool.Acquire() {
			c.AbortWithStatusJSON(503, gin.H{
				"error":          "TOO_MANY_REQUESTS",
				"message":        "Search capacity exhausted - bulkhead protection active",
				"pattern":        "bulkhead",
				"max_concurrent": searchWorkerPool.maxWorkers,
			})
			return
		}
		
		defer searchWorkerPool.Release()
		
		currentLoad := searchWorkerPool.CurrentLoad()
		if currentLoad >= 4 {
			log.Printf("[BULKHEAD] High load: %d/%d workers active", 
				currentLoad, searchWorkerPool.maxWorkers)
		}
		
		c.Next()
	}
}

func TimeoutMiddleware(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)

		finished := make(chan struct{})
		go func() {
			c.Next()
			close(finished)
		}()

		select {
		case <-finished:
			return
		case <-ctx.Done():
			c.AbortWithStatusJSON(503, gin.H{
				"error":   "REQUEST_TIMEOUT",
				"message": "Request exceeded timeout - fail fast protection active",
				"pattern": "timeout",
				"timeout": timeout.String(),
			})
			log.Printf("⏱️  [TIMEOUT] Request killed after %v", timeout)
		}
	}
}

var searchCircuitBreaker *gobreaker.CircuitBreaker

func init() {
	log.Println("[CIRCUIT-BREAKER] Initializing circuit breaker...")
	
	settings := gobreaker.Settings{
		Name:        "SearchEndpoint",
		MaxRequests: 3,
		Interval:    10 * time.Second,
		Timeout:     20 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			
			shouldTrip := counts.Requests >= 3 && failureRatio >= 0.5
			
			if counts.Requests%5 == 0 {
				log.Printf("[CIRCUIT-BREAKER] Status - Requests: %d, Failures: %d, Ratio: %.2f%%", 
					counts.Requests, counts.TotalFailures, failureRatio*100)
			}
			
			if shouldTrip {
				log.Printf("[CIRCUIT-BREAKER] *** OPENING CIRCUIT *** - Failures: %d/%d (%.0f%%)",
					counts.TotalFailures, counts.Requests, failureRatio*100)
			}
			
			return shouldTrip
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			log.Printf("[CIRCUIT-BREAKER] *** STATE CHANGE: %s → %s ***", from, to)
		},
	}
	
	searchCircuitBreaker = gobreaker.NewCircuitBreaker(settings)
	log.Printf("[CIRCUIT-BREAKER] Initialized with state: %s", searchCircuitBreaker.State())
}

func CircuitBreakerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		_, err := searchCircuitBreaker.Execute(func() (interface{}, error) {
			c.Next()
			
			status := c.Writer.Status()
			
			if status >= 500 {
				log.Printf("[CIRCUIT-BREAKER] Request FAILED with status %d", status)
				return nil, fmt.Errorf("server error: %d", status)
			}
			
			return nil, nil
		})

		if err != nil {
			state := searchCircuitBreaker.State()
			log.Printf("[CIRCUIT-BREAKER] Request REJECTED - circuit is %s", state)
			
			c.AbortWithStatusJSON(503, gin.H{
				"error":       "SERVICE_UNAVAILABLE",
				"message":     "Search temporarily unavailable - circuit breaker protection active",
				"pattern":     "circuit-breaker",
				"state":       state.String(),
				"retry_after": "20s",
			})
		}
	}
}

func GetMetrics() gin.H {
	return gin.H{
		"bulkhead": gin.H{
			"pool_name":       searchWorkerPool.name,
			"max_workers":     searchWorkerPool.maxWorkers,
			"active_workers":  searchWorkerPool.CurrentLoad(),
			"available_slots": searchWorkerPool.maxWorkers - searchWorkerPool.CurrentLoad(),
		},
		"circuit_breaker": gin.H{
			"name":  searchCircuitBreaker.Name,
			"state": searchCircuitBreaker.State().String(),
		},
	}
}