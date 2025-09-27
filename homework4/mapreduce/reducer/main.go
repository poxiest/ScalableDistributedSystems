package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
)

type ReduceRequest struct {
	ResultURLs []string `json:"result_urls" binding:"required,min=1"`
}

type ReduceResponse struct {
	FinalURL    string                 `json:"final_url"`
	Summary     map[string]interface{} `json:"summary"`
	Message     string                 `json:"message"`
	ProcessTime float64                `json:"process_time_seconds"`
}

type WordCount struct {
	Word  string `json:"word"`
	Count int    `json:"count"`
}

type MapResult struct {
	WordCounts map[string]int         `json:"word_counts"`
	Metadata   map[string]interface{} `json:"metadata"`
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

func (s *Service) reduceHandler(c *gin.Context) {
	startTime := time.Now()

	var req ReduceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("Invalid request: %v", err),
		})
		return
	}

	log.Printf("[Reduce] Processing %d map results", len(req.ResultURLs))

	// Aggregate all word counts
	totalCounts := make(map[string]int)
	totalWords := 0
	ctx := c.Request.Context()

	for i, resultURL := range req.ResultURLs {
		log.Printf("[Reduce] Processing result %d/%d: %s", i+1, len(req.ResultURLs), resultURL)

		// Parse S3 URL
		sourceBucket, sourceKey, err := parseS3URL(resultURL)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": fmt.Sprintf("Invalid S3 URL at index %d: %v", i, err),
			})
			return
		}

		// Download map result from S3
		getResp, err := s.s3Client.GetObject(ctx, &s3.GetObjectInput{
			Bucket: aws.String(sourceBucket),
			Key:    aws.String(sourceKey),
		})
		if err != nil {
			log.Printf("[Reduce] Failed to get result %d: %v", i, err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": fmt.Sprintf("Failed to get result %d from S3: %v", i, err),
			})
			return
		}
		defer getResp.Body.Close()

		// Read and parse JSON
		data, err := io.ReadAll(getResp.Body)
		if err != nil {
			log.Printf("[Reduce] Failed to read result %d: %v", i, err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": fmt.Sprintf("Failed to read result %d: %v", i, err),
			})
			return
		}

		var mapResult MapResult
		if err := json.Unmarshal(data, &mapResult); err != nil {
			log.Printf("[Reduce] Failed to parse result %d: %v", i, err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": fmt.Sprintf("Failed to parse map result %d: %v", i, err),
			})
			return
		}

		// Aggregate counts
		for word, count := range mapResult.WordCounts {
			totalCounts[word] += count
			totalWords += count
		}

		log.Printf("[Reduce] Aggregated result %d: %d unique words", i+1, len(mapResult.WordCounts))
	}

	log.Printf("[Reduce] Total aggregated: %d unique words, %d total words", len(totalCounts), totalWords)

	// Sort words by count (descending) for better readability
	var sortedWords []WordCount
	for word, count := range totalCounts {
		sortedWords = append(sortedWords, WordCount{Word: word, Count: count})
	}
	sort.Slice(sortedWords, func(i, j int) bool {
		if sortedWords[i].Count == sortedWords[j].Count {
			return sortedWords[i].Word < sortedWords[j].Word
		}
		return sortedWords[i].Count > sortedWords[j].Count
	})

	// Calculate statistics
	avgWordLength := calculateAvgWordLength(totalCounts)

	// Create final result object
	finalResult := map[string]interface{}{
		"total_unique_words": len(totalCounts),
		"total_word_count":   totalWords,
		"word_counts":        totalCounts,
		"statistics": map[string]interface{}{
			"avg_word_length": avgWordLength,
			"num_map_results": len(req.ResultURLs),
			"process_time_ms": time.Since(startTime).Milliseconds(),
		},
		"metadata": map[string]interface{}{
			"input_files": req.ResultURLs,
		},
	}

	// Convert to JSON
	jsonData, err := json.MarshalIndent(finalResult, "", "  ")
	if err != nil {
		log.Printf("[Reduce] Failed to marshal JSON: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to marshal JSON: %v", err),
		})
		return
	}

	// Upload final result to S3
	timestamp := time.Now().Unix()
	finalKey := fmt.Sprintf("final-results/result_%d.json", timestamp)

	_, err = s.s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.bucket),
		Key:         aws.String(finalKey),
		Body:        bytes.NewReader(jsonData),
		ContentType: aws.String("application/json"),
		Metadata: map[string]string{
			"reducer-instance": getHostname(),
			"num-map-results":  fmt.Sprintf("%d", len(req.ResultURLs)),
		},
	})
	if err != nil {
		log.Printf("[Reduce] Failed to upload final result: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("Failed to upload final result: %v", err),
		})
		return
	}

	finalURL := fmt.Sprintf("s3://%s/%s", s.bucket, finalKey)
	log.Printf("[Reduce] Uploaded final result to: %s", finalURL)

	// Prepare summary for response
	processTime := time.Since(startTime).Seconds()
	summary := map[string]interface{}{
		"total_unique_words": len(totalCounts),
		"total_word_count":   totalWords,
		"avg_word_length":    avgWordLength,
	}

	// Return final URL and summary
	c.JSON(http.StatusOK, ReduceResponse{
		FinalURL:    finalURL,
		Summary:     summary,
		Message:     fmt.Sprintf("Successfully reduced %d map results", len(req.ResultURLs)),
		ProcessTime: processTime,
	})
}

func getTopN(words []WordCount, n int) []map[string]interface{} {
	topN := []map[string]interface{}{}
	for i := 0; i < n && i < len(words); i++ {
		topN = append(topN, map[string]interface{}{
			"word":  words[i].Word,
			"count": words[i].Count,
			"rank":  i + 1,
		})
	}
	return topN
}

func calculateAvgWordLength(wordCounts map[string]int) float64 {
	totalLength := 0
	totalCount := 0
	for word, count := range wordCounts {
		totalLength += len(word) * count
		totalCount += count
	}
	if totalCount == 0 {
		return 0
	}
	return float64(totalLength) / float64(totalCount)
}

func (s *Service) healthHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"service":   "reducer",
		"bucket":    s.bucket,
		"hostname":  getHostname(),
		"timestamp": time.Now().Unix(),
	})
}

func (s *Service) statsHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"service":    "reducer",
		"version":    "1.0.0",
		"aws_region": os.Getenv("AWS_REGION"),
		"s3_bucket":  s.bucket,
		"hostname":   getHostname(),
		"uptime":     time.Since(startTime).String(),
	})
}

func getHostname() string {
	hostname, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return hostname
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
	router.POST("/reduce", service.reduceHandler)
	router.GET("/health", service.healthHandler)
	router.GET("/stats", service.statsHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Reducer service starting on port %s", port)
	log.Printf("Using S3 bucket: %s", service.bucket)

	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
