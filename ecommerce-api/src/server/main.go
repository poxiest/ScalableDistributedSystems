package main

import (
	"log"
	"net/http"
	"time"

	"ecommerce-api/handlers"
	"ecommerce-api/middleware"
	"ecommerce-api/services"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Initialize product service (this will load 100,000 products)
	log.Println("Initializing product service and loading 100,000 products...")
	productService := services.NewProductService()
	productHandler := handlers.NewProductHandler(productService)
	
	// Log the number of products loaded
	log.Printf("Successfully loaded %d products into memory", productService.GetTotalProductCount())

	// API v1 group
	v1 := router.Group("/v1")
	{
		// Product endpoints
		products := v1.Group("/products")
		{
			products.GET("/:productId", productHandler.GetProduct)
			products.POST("/:productId/details", productHandler.AddProductDetails)
			
			log.Println("Setting up PROTECTED search endpoint with 3 resilience patterns...")
			searchGroup := products.Group("/search")
			searchGroup.Use(
				middleware.TimeoutMiddleware(2*time.Second),    // PATTERN 1: Timeout (NEW!)
				middleware.BulkheadMiddleware(),                // PATTERN 2: Limit to 5 concurrent
				middleware.CircuitBreakerMiddleware(),          // PATTERN 3: Stop on 50% failures
			)
			{
				searchGroup.GET("", productHandler.SearchProducts)
			}
			log.Println("Protected search endpoint configured with Timeout + Bulkhead + Circuit Breaker")
		}
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":         "healthy",
			"total_products": productService.GetTotalProductCount(),
		})
	})

	port := ":8080"
	log.Printf("Starting server on port %s", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}