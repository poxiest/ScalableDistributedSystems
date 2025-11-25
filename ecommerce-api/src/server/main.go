package main

import (
	"log"
	"net/http"
	"os"

	"ecommerce-api/handlers"
	// "ecommerce-api/middleware"
	"ecommerce-api/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Gin router
	router := gin.Default()

	topicArn := os.Getenv("SNS_TOPIC_ARN")
	queueURL := os.Getenv("SQS_QUEUE_URL")

	var awsService *services.AWSService
	if topicArn != "" && queueURL != "" {
		awsService = services.NewAWSService(topicArn, queueURL)
		log.Println("AWS services initialized")
	}

	// Initialize product service (this will load 100,000 products)
	log.Println("Initializing product service and loading 100,000 products...")
	productService := services.NewProductService()
	productHandler := handlers.NewProductHandler(productService)

	orderService := services.NewOrderService(awsService)
	orderHandler := handlers.NewOrderHandler(orderService)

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

			products.GET("/search", productHandler.SearchProducts)

			// log.Println("Setting up PROTECTED search endpoint with resilience patterns...")
			// searchGroup := products.Group("/search")
			// searchGroup.Use(
			// 	middleware.BulkheadMiddleware(),       // PATTERN 1: Limit to 3 concurrent
			// 	middleware.CircuitBreakerMiddleware(), // PATTERN 2: Stop on 40% failures
			// )
			// {
			// 	searchGroup.GET("", productHandler.SearchProducts)
			// }
			// log.Println("Protected search endpoint.")
		}

		orders := v1.Group("/orders")
		{
			orders.POST("/sync", orderHandler.CreateOrderSync)
			orders.POST("/async", orderHandler.CreateOrderAsync)
		}
	}

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":         "healthy",
			"total_products": productService.GetTotalProductCount(),
		})
	})
	router.HEAD("/health", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	port := ":8080"
	log.Printf("Starting server on port %s", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}