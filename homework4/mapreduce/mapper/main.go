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
    "strings"
    "time"
    "unicode"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/s3"
    "github.com/gin-gonic/gin"
)

type MapRequest struct {
    ChunkURL string `json:"chunk_url" binding:"required"`
}

type MapResponse struct {
    ResultURL   string            `json:"result_url"`
    WordCount   int               `json:"word_count"`
    UniqueWords int               `json:"unique_words"`
    Message     string            `json:"message"`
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

func normalizeWord(word string) string {
    // Remove punctuation and convert to lowercase
    word = strings.ToLower(word)
    
    // Remove leading/trailing punctuation but keep internal punctuation
    word = strings.TrimFunc(word, func(r rune) bool {
        return !unicode.IsLetter(r) && !unicode.IsDigit(r)
    })
    
    // Handle contractions properly (don't -> dont, it's -> its)
    word = strings.ReplaceAll(word, "'", "")
    word = strings.ReplaceAll(word, "'", "")
    
    return word
}

func (s *Service) mapHandler(c *gin.Context) {
    var req MapRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": fmt.Sprintf("Invalid request: %v", err),
        })
        return
    }

    log.Printf("[Map] Processing chunk: %s", req.ChunkURL)

    // Parse S3 URL
    sourceBucket, sourceKey, err := parseS3URL(req.ChunkURL)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": err.Error(),
        })
        return
    }

    // Download chunk from S3
    ctx := c.Request.Context()
    getResp, err := s.s3Client.GetObject(ctx, &s3.GetObjectInput{
        Bucket: aws.String(sourceBucket),
        Key:    aws.String(sourceKey),
    })
    if err != nil {
        log.Printf("[Map] Failed to get chunk: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": fmt.Sprintf("Failed to get chunk from S3: %v", err),
        })
        return
    }
    defer getResp.Body.Close()

    // Read content
    content, err := io.ReadAll(getResp.Body)
    if err != nil {
        log.Printf("[Map] Failed to read chunk: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": fmt.Sprintf("Failed to read chunk: %v", err),
        })
        return
    }

    // Count words
    wordCounts := make(map[string]int)
    words := strings.Fields(string(content))
    totalWords := 0
    
    for _, word := range words {
        normalized := normalizeWord(word)
        if normalized != "" {
            wordCounts[normalized]++
            totalWords++
        }
    }

    log.Printf("[Map] Processed %d words, %d unique words", totalWords, len(wordCounts))

    // Create result with metadata
    result := map[string]interface{}{
        "word_counts": wordCounts,
        "metadata": map[string]interface{}{
            "total_words":  totalWords,
            "unique_words": len(wordCounts),
            "chunk_url":    req.ChunkURL,
            "processed_at": time.Now().Unix(),
        },
    }

    // Convert to JSON
    jsonData, err := json.MarshalIndent(result, "", "  ")
    if err != nil {
        log.Printf("[Map] Failed to marshal JSON: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": fmt.Sprintf("Failed to marshal JSON: %v", err),
        })
        return
    }

    // Upload result to S3
    timestamp := time.Now().UnixNano()
    resultKey := fmt.Sprintf("map-results/result_%d.json", timestamp)
    
    _, err = s.s3Client.PutObject(ctx, &s3.PutObjectInput{
        Bucket:      aws.String(s.bucket),
        Key:         aws.String(resultKey),
        Body:        bytes.NewReader(jsonData),
        ContentType: aws.String("application/json"),
        Metadata: map[string]string{
            "mapper-instance": getHostname(),
            "chunk-url":       req.ChunkURL,
        },
    })
    if err != nil {
        log.Printf("[Map] Failed to upload result: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": fmt.Sprintf("Failed to upload result: %v", err),
        })
        return
    }

    resultURL := fmt.Sprintf("s3://%s/%s", s.bucket, resultKey)
    log.Printf("[Map] Uploaded result to: %s", resultURL)

    // Return result URL
    c.JSON(http.StatusOK, MapResponse{
        ResultURL:   resultURL,
        WordCount:   totalWords,
        UniqueWords: len(wordCounts),
        Message:     fmt.Sprintf("Successfully processed %d words", totalWords),
    })
}

func (s *Service) healthHandler(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "status":    "healthy",
        "service":   "mapper",
        "bucket":    s.bucket,
        "hostname":  getHostname(),
        "timestamp": time.Now().Unix(),
    })
}

func (s *Service) statsHandler(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{
        "service":    "mapper",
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
    router.POST("/map", service.mapHandler)
    router.GET("/health", service.healthHandler)
    router.GET("/stats", service.statsHandler)

    port := os.Getenv("PORT")
    if port == "" {
        port = "8080"
    }

    log.Printf("Mapper service starting on port %s", port)
    log.Printf("Using S3 bucket: %s", service.bucket)
    log.Printf("Hostname: %s", getHostname())
    
    if err := router.Run(":" + port); err != nil {
        log.Fatal("Failed to start server:", err)
    }
}