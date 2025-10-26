package handlers

import (
	"ecommerce-api/models"
	"ecommerce-api/services"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// OrderHandler handles order-related HTTP requests
type OrderHandler struct {
	service *services.OrderService
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(service *services.OrderService) *OrderHandler {
	return &OrderHandler{
		service: service,
	}
}

// CreateOrderSync handles POST /orders/sync - Synchronous order processing with semaphore
func (h *OrderHandler) CreateOrderSync(c *gin.Context) {
	var req models.OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "INVALID_INPUT",
			Message: "Invalid order data",
			Details: err.Error(),
		})
		return
	}
	
	startTime := time.Now()
	
	// Process order synchronously (blocks until payment is verified)
	order, err := h.service.ProcessOrderSync(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "ORDER_PROCESSING_FAILED",
			Message: "Failed to process order",
			Details: err.Error(),
		})
		return
	}
	
	duration := time.Since(startTime)
	log.Printf("[SYNC] Order %s processed in %.2fs", order.OrderID, duration.Seconds())
	
	// Return 200 OK
	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) CreateOrderAsync(c *gin.Context) {
	var req models.OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "INVALID_INPUT",
			Message: "Invalid order data",
			Details: err.Error(),
		})
		return
	}
	
	startTime := time.Now()
	
	// Process order asynchronously (just publish to SNS)
	order, err := h.service.ProcessOrderAsync(&req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "ORDER_SUBMISSION_FAILED",
			Message: "Failed to submit order",
			Details: err.Error(),
		})
		return
	}
	
	duration := time.Since(startTime)
	log.Printf("[ASYNC] Order %s accepted in %.2fms", order.OrderID, duration.Seconds()*1000)
	
	// Return 202 Accepted immediately
	c.JSON(http.StatusAccepted, gin.H{
		"order_id": order.OrderID,
		"status":   "pending",
		"message":  "Order accepted and queued for processing",
	})
}