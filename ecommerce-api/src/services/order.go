package services

import (
	"ecommerce-api/models"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Payment verification semaphore - limits concurrent payment processing
// This simulates the bottleneck: only X payments can be verified at once
// 5 orders/sec and 3sec per order, so 15
var paymentSemaphore = make(chan struct{}, 15)

// OrderService handles order business logic
type OrderService struct {
	mu         sync.RWMutex
	orders     map[string]*models.Order
	awsService *AWSService
}

// NewOrderService creates a new order service
func NewOrderService(awsService *AWSService) *OrderService {
	return &OrderService{
		orders:     make(map[string]*models.Order),
		awsService: awsService,
	}
}

// ProcessOrderSync processes an order synchronously with payment verification
func (s *OrderService) ProcessOrderSync(req *models.OrderRequest) (*models.Order, error) {
	// Generate unique order ID
	orderID := uuid.New().String()

	// Create order with pending status
	order := &models.Order{
		OrderID:    orderID,
		CustomerID: req.CustomerID,
		Status:     "completed",
		Items:      req.Items,
		CreatedAt:  time.Now(),
	}

	// Verify payment (synchronous with 3-second delay using semaphore)
	if err := s.verifyPaymentWithSemaphore(orderID); err != nil {
		order.Status = "failed"
		return nil, err
	}

	return order, nil
}

// verifyPaymentWithSemaphore simulates payment verification with semaphore-based throttling
func (s *OrderService) verifyPaymentWithSemaphore(orderID string) error {
	// Acquire semaphore (blocks if channel is full)
	paymentSemaphore <- struct{}{}
	// Simulate 3-second payment verification
	time.Sleep(3 * time.Second)
	// Release semaphore
	<-paymentSemaphore
	return nil
}

func (s *OrderService) ProcessOrderAsync(req *models.OrderRequest) (*models.Order, error) {
	// Generate unique order ID
	orderID := uuid.New().String()

	// Create order with pending status
	order := &models.Order{
		OrderID:    orderID,
		CustomerID: req.CustomerID,
		Status:     "pending",
		Items:      req.Items,
		CreatedAt:  time.Now(),
	}

	// Publish to SNS
	orderJSON, err := json.Marshal(order)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal order: %v", err)
	}

	if err := s.awsService.PublishOrderEvent(string(orderJSON)); err != nil {
		return nil, fmt.Errorf("failed to publish order event: %v", err)
	}

	log.Printf("[ORDER-ASYNC] Order %s published to SNS successfully", orderID)

	return order, nil
}

func (s *OrderService) ProcessOrderFromQueue(order *models.Order) error {
	log.Printf("[WORKER] Processing order %s from queue", order.OrderID)

	// Verify payment (3-second delay)
	log.Printf("[WORKER] Order %s - Starting payment verification", order.OrderID)
	time.Sleep(3 * time.Second)
	log.Printf("[WORKER] Order %s - Payment verified", order.OrderID)

	log.Printf("[WORKER] Order %s - Completed", order.OrderID)

	return nil
}
