package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"ecommerce-api/models"
	"ecommerce-api/services"

	"github.com/aws/aws-sdk-go/service/sqs"
)

func main() {
	// Get environment variables
	topicArn := os.Getenv("SNS_TOPIC_ARN")
	queueURL := os.Getenv("SQS_QUEUE_URL")

	if topicArn == "" || queueURL == "" {
		log.Fatal("SNS_TOPIC_ARN and SQS_QUEUE_URL must be set")
	}

	log.Println("[PROCESSOR] Starting order processor...")
	log.Printf("[PROCESSOR] SNS Topic: %s", topicArn)
	log.Printf("[PROCESSOR] SQS Queue: %s", queueURL)

	// Initialize services
	awsService := services.NewAWSService(topicArn, queueURL)
	orderService := services.NewOrderService(awsService)

	// Start worker
	var wg sync.WaitGroup
	stopChan := make(chan os.Signal, 1)
	signal.Notify(stopChan, syscall.SIGINT, syscall.SIGTERM)

	for i := 0; i < 18; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			processOrders(workerID, awsService, orderService, stopChan)
		}(i + 1)
	}

	log.Println("[PROCESSOR] Order processor started. Waiting for messages...")

	// Wait for shutdown signal
	<-stopChan
	log.Println("[PROCESSOR] Shutting down...")

	wg.Wait()
	log.Println("[PROCESSOR] Shutdown complete")
}

func processOrders(workerID int, awsService *services.AWSService, orderService *services.OrderService, stopChan chan os.Signal) {
	log.Printf("[WORKER-%d] Started", workerID)

	for {
		select {
		case <-stopChan:
			log.Printf("[WORKER-%d] Stopping", workerID)
			return
		default:
			// Receive up to 10 messages (SQS limit)
			messages, err := awsService.ReceiveMessages(10)
			if err != nil {
				log.Printf("[WORKER-%d] Error receiving messages: %v", workerID, err)
				time.Sleep(1 * time.Second)
				continue
			}

			if len(messages) == 0 {
				// Long polling will wait, so this is normal
				continue
			}

			log.Printf("[WORKER-%d] Received %d messages", workerID, len(messages))

			// Process each message in parallel within this worker
			var wg sync.WaitGroup
			for _, msg := range messages {
				wg.Add(1)
				go func(message *sqs.Message) {
					defer wg.Done()
					processMessage(workerID, awsService, orderService, message)
				}(msg)
			}

			wg.Wait()
		}
	}
}

func processMessage(workerID int, awsService *services.AWSService, orderService *services.OrderService, message *sqs.Message) {
	log.Printf("[WORKER-%d] Processing message: %s", workerID, *message.MessageId)

	var snsMessage struct {
		Message string `json:"Message"`
	}

	if err := json.Unmarshal([]byte(*message.Body), &snsMessage); err != nil {
		log.Printf("[WORKER-%d] Error parsing SNS wrapper: %v", workerID, err)
		return
	}

	var order models.Order
	if err := json.Unmarshal([]byte(snsMessage.Message), &order); err != nil {
		log.Printf("[WORKER-%d] Error parsing order: %v", workerID, err)
		return
	}

	if err := orderService.ProcessOrderFromQueue(&order); err != nil {
		log.Printf("[WORKER-%d] Error processing order %s: %v", workerID, order.OrderID, err)
		return
	}

	if err := awsService.DeleteMessage(*message.ReceiptHandle); err != nil {
		log.Printf("[WORKER-%d] Error deleting message: %v", workerID, err)
		return
	}

	log.Printf("[WORKER-%d] Successfully processed order %s", workerID, order.OrderID)
}
