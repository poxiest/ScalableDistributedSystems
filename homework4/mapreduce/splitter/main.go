package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
)

type SplitRequest struct {
	S3URL     string `json:"s3_url" binding:"required"`
	NumChunks int    `json:"num_chunks"`
}

type SplitResponse struct {
	ChunkURLs []string `json:"chunk_urls"`
	Message   string   `json:"message"`
}

type Service struct {
	s3Client *s3.Client
	bucket   string
}

func NewService() (*Service, error) {
	// Load AWS configuration
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %w", err)
	}

	bucket := os.Getenv("S3_BUCKET")
	if bucket == "" {
		bucket = "mapreduce-bucket-vishaak98"
	}

	return &Service{
		s3Client: s3.NewFromConfig(cfg),
		bucket:   bucket,
	}, nil
}

func parseS3URL(s3URL string) (bucket, key string, err error) {
	if !strings.HasPrefix(s3URL, "s3://") {
		return "", "", fmt.Errorf("invalid S3 URL format, must start with s3://")
	}
	parts := strings.SplitN(strings.TrimPrefix(s3URL, "s3://"), "/", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid S3 URL format, must be s3://bucket/key")
	}
	return parts[0], parts[1], nil
}

func (s *Service) splitHandler(c *gin.Context) {
	var req SplitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	// Default to 3 chunks if not specified
	if req.NumChunks <= 0 {
		req.NumChunks = 3
	}

	log.Printf("[Split] Processing file %s into %d chunks", req.S3URL, req.NumChunks)

	// Parse S3 URL
	sourceBucket, sourceKey, err := parseS3URL(req.S3URL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Download the file from S3
	ctx := c.Request.Context()
	getResp, err := s.s3Client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(sourceBucket),
		Key:    aws.String(sourceKey),
	})
	if err != nil {
		log.Printf("[Split] Failed to get object: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to get object from S3: %v", err),
		})
		return
	}
	defer getResp.Body.Close()

	// Read the entire content
	content, err := io.ReadAll(getResp.Body)
	if err != nil {
		log.Printf("[Split] Failed to read content: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to read content: %v", err),
		})
		return
	}

	// Split content into chunks
	text := string(content)
	words := strings.Fields(text)

	if len(words) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Input file is empty or contains no words",
		})
		return
	}

	chunkSize := len(words) / req.NumChunks
	if chunkSize == 0 {
		chunkSize = 1
		req.NumChunks = len(words) // Adjust chunks to word count
	}

	var chunkURLs []string
	timestamp := time.Now().Unix()

	for i := 0; i < req.NumChunks; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == req.NumChunks-1 {
			end = len(words)
		}
		if start >= len(words) {
			break
		}

		chunkText := strings.Join(words[start:end], " ")
		chunkKey := fmt.Sprintf("chunks/chunk_%d_%d.txt", timestamp, i)

		// Upload chunk to S3
		_, err := s.s3Client.PutObject(ctx, &s3.PutObjectInput{
			Bucket:      aws.String(s.bucket),
			Key:         aws.String(chunkKey),
			Body:        bytes.NewReader([]byte(chunkText)),
			ContentType: aws.String("text/plain"),
		})
		if err != nil {
			log.Printf("[Split] Failed to upload chunk %d: %v", i, err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": fmt.Sprintf("Failed to upload chunk %d: %v", i, err),
			})
			return
		}

		chunkURL := fmt.Sprintf("s3://%s/%s", s.bucket, chunkKey)
		chunkURLs = append(chunkURLs, chunkURL)
		log.Printf("[Split] Created chunk %d: %s (%d words)", i, chunkURL, len(strings.Fields(chunkText)))
	}

	// Return chunk URLs
	c.JSON(http.StatusOK, SplitResponse{
		ChunkURLs: chunkURLs,
		Message:   fmt.Sprintf("Successfully split into %d chunks", len(chunkURLs)),
	})

	log.Printf("[Split] Successfully created %d chunks from %d words", len(chunkURLs), len(words))
}

func (s *Service) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"service":   "splitter",
		"bucket":    s.bucket,
		"timestamp": time.Now().Unix(),
	})
}

func (s *Service) statsHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"service":    "splitter",
		"version":    "1.0.0",
		"aws_region": os.Getenv("AWS_REGION"),
		"s3_bucket":  s.bucket,
		"uptime":     time.Since(startTime).String(),
	})
}

var startTime time.Time

func main() {
	startTime = time.Now()

	// Initialize service
	service, err := NewService()
	if err != nil {
		log.Fatal("Failed to initialize service:", err)
	}

	// Create Gin router with default middleware
	router := gin.Default()

	// Routes
	router.POST("/split", service.splitHandler)
	router.GET("/health", service.healthHandler)
	router.GET("/stats", service.statsHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Splitter service starting on port %s", port)
	log.Printf("Using S3 bucket: %s", service.bucket)

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
