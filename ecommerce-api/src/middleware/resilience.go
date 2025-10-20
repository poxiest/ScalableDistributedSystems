package middleware

import (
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

var searchWorkerPool = NewWorkerPool("SearchPool", 10)

func BulkheadMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !searchWorkerPool.Acquire() {
			c.AbortWithStatusJSON(503, gin.H{
				"error":          "TOO_MANY_REQUESTS",
				"message":        "Search capacity exhausted",
				"pattern":        "bulkhead",
				"max_concurrent": searchWorkerPool.maxWorkers,
			})
			return
		}
		
		defer searchWorkerPool.Release()
		
		currentLoad := searchWorkerPool.CurrentLoad()
		log.Printf("[BULKHEAD] Request processing (%d/%d workers active)", 
			currentLoad, searchWorkerPool.maxWorkers)
		
		c.Next()
	}
}

var searchCircuitBreaker *gobreaker.CircuitBreaker

func init() {
	log.Println("[CIRCUIT-BREAKER] Initializing circuit breaker...")
	
	settings := gobreaker.Settings{
		Name:        "SearchEndpoint",
		MaxRequests: 3,
		Interval:    10 * time.Second,
		Timeout:     30 * time.Second,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			failureRatio := float64(counts.TotalFailures) / float64(counts.Requests)
			shouldTrip := counts.Requests >= 5 && failureRatio >= 0.6
			
			// LOG EVERY CHECK
			log.Printf("[CIRCUIT-BREAKER] Check - Requests: %d, Failures: %d, Ratio: %.2f%%", 
				counts.Requests, counts.TotalFailures, failureRatio*100)
			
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
		// Log EVERY request attempt
		state := searchCircuitBreaker.State()
		log.Printf("[CIRCUIT-BREAKER] Request received, circuit state: %s", state)
		
		_, err := searchCircuitBreaker.Execute(func() (interface{}, error) {
			c.Next()
			
			status := c.Writer.Status()
			log.Printf("[CIRCUIT-BREAKER] Response status: %d", status)
			
			if status >= 500 {
				log.Printf("[CIRCUIT-BREAKER] Marking as FAILURE (status %d)", status)
				return nil, fmt.Errorf("server error: %d", status)
			}
			
			log.Printf("[CIRCUIT-BREAKER] Marking as SUCCESS (status %d)", status)
			return nil, nil
		})

		if err != nil {
			state := searchCircuitBreaker.State()
			log.Printf("[CIRCUIT-BREAKER] Request REJECTED - circuit is %s", state)
			
			c.AbortWithStatusJSON(503, gin.H{
				"error":       "SERVICE_UNAVAILABLE",
				"message":     "Search temporarily unavailable",
				"pattern":     "circuit-breaker",
				"state":       state.String(),
				"retry_after": "30s",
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