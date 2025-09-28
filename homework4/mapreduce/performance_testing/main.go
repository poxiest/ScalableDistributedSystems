package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

// Request/Response structures
type SplitRequest struct {
	S3URL      string `json:"s3_url"`
	numchuncks int    `json:"num_chunks"`
}

type SplitResponse struct {
	ChunkURLs []string `json:"chunk_urls"`
	Message   string   `json:"message"`
}

type MapRequest struct {
	ChunkURL string `json:"chunk_url"`
}

type MapResponse struct {
	ResultURL string `json:"result_url"`
}

type ReduceRequest struct {
	ResultURLs []string `json:"result_urls"`
}

type ReduceResponse struct {
	FinalURL    string                 `json:"final_url"`
	Summary     map[string]interface{} `json:"summary"`
	Message     string                 `json:"message"`
	ProcessTime float64                `json:"process_time_seconds"`
}

func main() {
	// Get configuration from environment variables or use defaults
	splitterHost := "http://3.88.39.56:8080"
	mapper1Host := "http://44.197.244.5:8080"
	mapper2Host := "http://3.95.215.19:8080"
	mapper3Host := "http://52.3.245.114:8080"
	reducerHost := "http://3.87.12.1:8080"
	// inputFile := "s3://mapreduce-bucket-vishaak98/large_sample.txt"
	inputFile := "s3://mapreduce-bucket-vishaak98/sample_txt.txt"

	mapperHosts := []string{mapper1Host, mapper2Host, mapper3Host}

	fmt.Println("\n========================================")
	fmt.Println("Starting MapReduce Job")
	fmt.Println("========================================")
	fmt.Printf("Input: %s\n", inputFile)
	fmt.Printf("Splitter: %s\n", splitterHost)
	fmt.Printf("Mappers: %v\n", mapperHosts)
	fmt.Printf("Reducer: %s\n", reducerHost)
	fmt.Println("========================================\n")

	// Track total time
	totalStart := time.Now()

	// Step 1: Split the file
	fmt.Println("PHASE 1: Splitting file...")
	splitStart := time.Now()

	chunkURLs, err := callSplitter(splitterHost, inputFile)
	if err != nil {
		log.Fatalf("Split failed: %v", err)
	}

	splitDuration := time.Since(splitStart)
	fmt.Printf("Split completed in %v\n", splitDuration)
	fmt.Printf("   Created %d chunks\n\n", len(chunkURLs))

	// Step 2: Map phase (parallel)
	fmt.Println("PHASE 2: Mapping (parallel)...")
	mapStart := time.Now()

	mapResults, err := callMappersSequentially(mapperHosts, chunkURLs)
	if err != nil {
		log.Fatalf("Map phase failed: %v", err)
	}

	mapDuration := time.Since(mapStart)
	fmt.Printf("Map completed in %v\n", mapDuration)
	fmt.Printf("   Processed %d chunks\n\n", len(mapResults))

	// Step 3: Reduce phase
	fmt.Println("PHASE 3: Reducing...")
	reduceStart := time.Now()

	finalResult, err := callReducer(reducerHost, mapResults)
	if err != nil {
		log.Fatalf("Reduce failed: %v", err)
	}

	reduceDuration := time.Since(reduceStart)
	fmt.Printf("Reduce completed in %v\n\n", reduceDuration)

	// Calculate total time
	totalDuration := time.Since(totalStart)

	// Print results
	fmt.Println("========================================")
	fmt.Println("JOB COMPLETED SUCCESSFULLY!")
	fmt.Println("========================================")
	fmt.Printf("Final result: %s\n", finalResult.FinalURL)

	fmt.Println("\nPerformance Metrics:")
	fmt.Println("========================================")
	fmt.Printf("Split time:   %v (%.1f%%)\n", splitDuration, 100*float64(splitDuration)/float64(totalDuration))
	fmt.Printf("Map time:     %v (%.1f%%)\n", mapDuration, 100*float64(mapDuration)/float64(totalDuration))
	fmt.Printf("Reduce time:  %v (%.1f%%)\n", reduceDuration, 100*float64(reduceDuration)/float64(totalDuration))
	fmt.Println("----------------------------------------")
	fmt.Printf("TOTAL TIME:   %v\n", totalDuration)
	fmt.Println("========================================")
}

func callSplitter(splitterHost, inputFile string) ([]string, error) {
	reqBody := SplitRequest{
		S3URL:      inputFile,
		numchuncks: 3,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := http.Post(splitterHost+"/split", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to call splitter: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("splitter returned error %d: %s", resp.StatusCode, body)
	}

	var splitResp SplitResponse
	if err := json.NewDecoder(resp.Body).Decode(&splitResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("Split respone: %s\n", splitResp)

	return splitResp.ChunkURLs, nil
}

func callMappersInParallel(mapperHosts []string, chunkURLs []string) ([]string, error) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := make([]string, 0, len(chunkURLs))
	errors := make(chan error, len(chunkURLs))

	for i, chunkURL := range chunkURLs {
		wg.Add(1)
		mapperHost := mapperHosts[i%len(mapperHosts)] // Round-robin distribution

		go func(mapper string, chunk string, index int) {
			defer wg.Done()

			fmt.Printf("   Mapper %d processing chunk %d...\n", (index%len(mapperHosts))+1, index+1)

			reqBody := MapRequest{ChunkURL: chunk}
			jsonData, err := json.Marshal(reqBody)
			if err != nil {
				errors <- fmt.Errorf("mapper %d: failed to marshal request: %w", index, err)
				return
			}

			resp, err := http.Post(mapper+"/map", "application/json", bytes.NewBuffer(jsonData))
			if err != nil {
				errors <- fmt.Errorf("mapper %d: failed to call: %w", index, err)
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				body, _ := io.ReadAll(resp.Body)
				errors <- fmt.Errorf("mapper %d: returned error %d: %s", index, resp.StatusCode, body)
				return
			}

			var mapResp MapResponse
			if err := json.NewDecoder(resp.Body).Decode(&mapResp); err != nil {
				errors <- fmt.Errorf("mapper %d: failed to decode response: %w", index, err)
				return
			}

			mu.Lock()
			results = append(results, mapResp.ResultURL)
			mu.Unlock()

			fmt.Printf("   Mapper %d result: %s\n", (index%len(mapperHosts))+1, mapResp.ResultURL)
		}(mapperHost, chunkURL, i)
	}

	wg.Wait()
	close(errors)

	// Check for any errors
	for err := range errors {
		if err != nil {
			return nil, err
		}
	}

	return results, nil
}

func callMappersSequentially(mapperHosts []string, chunkURLs []string) ([]string, error) {
	results := make([]string, 0, len(chunkURLs))

	for i, chunkURL := range chunkURLs {
		mapperHost := mapperHosts[i%len(mapperHosts)]

		startTime := time.Now()
		fmt.Printf("   [Sequential] Mapper %d processing chunk %d...\n", (i%len(mapperHosts))+1, i+1)

		reqBody := MapRequest{ChunkURL: chunkURL}
		jsonData, err := json.Marshal(reqBody)
		if err != nil {
			return nil, fmt.Errorf("mapper %d: failed to marshal request: %w", i, err)
		}

		resp, err := http.Post(mapperHost+"/map", "application/json", bytes.NewBuffer(jsonData))
		if err != nil {
			return nil, fmt.Errorf("mapper %d: failed to call: %w", i, err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("mapper %d: returned error %d: %s", i, resp.StatusCode, body)
		}

		var mapResp MapResponse
		if err := json.NewDecoder(resp.Body).Decode(&mapResp); err != nil {
			return nil, fmt.Errorf("mapper %d: failed to decode response: %w", i, err)
		}

		results = append(results, mapResp.ResultURL)

		fmt.Printf("   [Sequential] Mapper %d result: %s\n", (i%len(mapperHosts))+1, mapResp.ResultURL)

		duration := time.Since(startTime)
		fmt.Printf("   [Sequential] Mapper %d completed chunk %d in %v\n", (i%len(mapperHosts))+1, i+1, duration)
	}

	return results, nil
}

func callReducer(reducerHost string, mapResults []string) (*ReduceResponse, error) {
	reqBody := ReduceRequest{ResultURLs: mapResults}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := http.Post(reducerHost+"/reduce", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to call reducer: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("reducer returned error %d: %s", resp.StatusCode, body)
	}

	var reduceResp ReduceResponse
	if err := json.NewDecoder(resp.Body).Decode(&reduceResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	fmt.Printf("Reduce response: %s\n", reduceResp)

	return &reduceResp, nil
}
