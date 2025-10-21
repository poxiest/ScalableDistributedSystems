package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"ecommerce-api/models"
	"ecommerce-api/services"

	"github.com/gin-gonic/gin"
)

// ProductHandler handles product-related HTTP requests
type ProductHandler struct {
	service *services.ProductService
}

// NewProductHandler creates a new product handler
func NewProductHandler(service *services.ProductService) *ProductHandler {
	return &ProductHandler{
		service: service,
	}
}

// Memory leak: never-cleaned cache
var leakyCache = make(map[string][]byte)
var cacheMutex sync.Mutex

// GetProduct handles GET /products/:productId
func (h *ProductHandler) GetProduct(c *gin.Context) {
	// Parse and validate product ID
	productIDStr := c.Param("productId")
	productID, err := strconv.ParseInt(productIDStr, 10, 32)
	if err != nil || productID < 1 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "INVALID_PRODUCT_ID",
			Message: "Invalid product ID format",
			Details: "Product ID must be a positive integer",
		})
		return
	}

	// Retrieve product from service
	product, err := h.service.GetProduct(int32(productID))
	if err != nil {
		c.JSON(http.StatusNotFound, models.ErrorResponse{
			Error:   "PRODUCT_NOT_FOUND",
			Message: "Product not found",
			Details: err.Error(),
		})
		return
	}

	// Return product
	c.JSON(http.StatusOK, product)
}

// AddProductDetails handles POST /products/:productId/details
func (h *ProductHandler) AddProductDetails(c *gin.Context) {
	// Parse and validate product ID
	productIDStr := c.Param("productId")
	productID, err := strconv.ParseInt(productIDStr, 10, 32)
	if err != nil || productID < 1 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "INVALID_PRODUCT_ID",
			Message: "Invalid product ID format",
			Details: "Product ID must be a positive integer",
		})
		return
	}

	// Parse request body
	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "INVALID_INPUT",
			Message: "Invalid input data",
			Details: err.Error(),
		})
		return
	}

	// Add or update product
	if err := h.service.AddOrUpdateProduct(int32(productID), &product); err != nil {
		c.JSON(http.StatusInternalServerError, models.ErrorResponse{
			Error:   "INTERNAL_ERROR",
			Message: "Failed to add product details",
			Details: err.Error(),
		})
		return
	}

	// Return 204 No Content on success
	c.Status(http.StatusNoContent)
}

// SearchProducts handles GET /products/search
func (h *ProductHandler) SearchProducts(c *gin.Context) {
	// Get query parameters
	query := c.Query("q")
	brand := c.Query("brand")
	category := c.Query("category")

	// At least one search parameter is required
	if query == "" && brand == "" && category == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "MISSING_QUERY",
			Message: "At least one search parameter is required",
			Details: "Please provide 'q', 'brand', or 'category' query parameter",
		})
		return
	}

	// INTENTIONAL BUG: Memory leak - cache never gets cleaned
	// Each search allocates 3MB that's never freed
	leakMemory(query)

	var searchTerms []string
	if query != "" {
		searchTerms = append(searchTerms, query)
	}
	if brand != "" {
		searchTerms = append(searchTerms, brand)
	}
	if category != "" {
		searchTerms = append(searchTerms, category)
	}

	combinedQuery := strings.Join(searchTerms, ",")

	// Perform search
	searchResponse, _ := h.service.SearchProducts(combinedQuery)

	// Return search results
	c.JSON(http.StatusOK, searchResponse)
}

// leakMemory allocates memory that never gets freed
func leakMemory(query string) {
	cacheMutex.Lock()
	defer cacheMutex.Unlock()

	// Create unique key for each request (never reuses cache)
	key := fmt.Sprintf("%s-%d", query, time.Now().UnixNano())

	// Allocate 3MB per request that never gets freed
	leakyCache[key] = make([]byte, 1*1024*1024)

	// Log memory growth every 10 requests
	if len(leakyCache)%10 == 0 {
		memoryMB := len(leakyCache) * 1
		log.Printf("[MEMORY-LEAK] Cache size: %d entries ≈ %d MB",
			len(leakyCache), memoryMB)
	}
}
