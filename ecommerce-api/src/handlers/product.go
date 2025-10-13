package handlers

import (
	"net/http"
	"strconv"
	"strings"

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
	
	// Combine search terms with comma separation for OR logic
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