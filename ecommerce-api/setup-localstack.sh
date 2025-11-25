#!/bin/bash

# LocalStack SNS/SQS Setup Script
# Run this after starting LocalStack to create the required resources

echo "Creating SNS topic and SQS queue in LocalStack..."

# Create SNS topic
echo "Creating SNS topic: order-events"
docker-compose exec -T localstack awslocal sns create-topic --name order-events

# Create SQS queue
echo "Creating SQS queue: order-queue"
docker-compose exec -T localstack awslocal sqs create-queue --queue-name order-queue

# Subscribe SQS to SNS
echo "Subscribing SQS queue to SNS topic"
docker-compose exec -T localstack awslocal sns subscribe \
  --topic-arn arn:aws:sns:us-east-1:000000000000:order-events \
  --protocol sqs \
  --notification-endpoint arn:aws:sqs:us-east-1:000000000000:order-queue

echo ""
echo "✅ LocalStack resources created successfully!"
echo ""
echo "Verify with:"
echo "  docker-compose exec localstack awslocal sns list-topics"
echo "  docker-compose exec localstack awslocal sqs list-queues"
echo ""
echo "Test async order:"
echo "  curl -X POST http://localhost:8080/v1/orders/async \\"
echo "    -H 'Content-Type: application/json' \\"
echo "    -d '{\"customer_id\": 123, \"items\": [{\"product_id\": 1, \"quantity\": 2, \"price\": 29.99}]}'"
