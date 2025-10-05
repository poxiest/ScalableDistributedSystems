package main

import (
	"log"
	"net/http"

	"ecommerce-api/handlers"
	"ecommerce-api/services"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Gin router
	router := gin.Default()

	// Initialize product service
	productService := services.NewProductService()
	productHandler := handlers.NewProductHandler(productService)

	// API v1 group
	v1 := router.Group("/v1")
	{
		// Product endpoints
		products := v1.Group("/products")
		{
			products.GET("/:productId", productHandler.GetProduct)
			products.POST("/:productId/details", productHandler.AddProductDetails)
		}
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	port := ":8080"
	log.Printf("Starting server on port %s", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
