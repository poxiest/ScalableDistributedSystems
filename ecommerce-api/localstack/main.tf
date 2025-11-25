terraform {
  required_version = ">= 1.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

# SNS Topic for Order Events
resource "aws_sns_topic" "order_events" {
  name = "order-events"

  tags = {
    Environment = "local"
    Service     = "ecommerce-api"
  }
}

# SQS Queue for Order Processing
resource "aws_sqs_queue" "order_queue" {
  name                       = "order-queue"
  delay_seconds              = 0
  max_message_size           = 262144
  message_retention_seconds  = 345600
  receive_wait_time_seconds  = 20
  visibility_timeout_seconds = 30

  tags = {
    Environment = "local"
    Service     = "ecommerce-api"
  }
}

# SQS Queue Policy to allow SNS to send messages
resource "aws_sqs_queue_policy" "order_queue_policy" {
  queue_url = aws_sqs_queue.order_queue.id

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Principal = {
          Service = "sns.amazonaws.com"
        }
        Action   = "sqs:SendMessage"
        Resource = aws_sqs_queue.order_queue.arn
        Condition = {
          ArnEquals = {
            "aws:SourceArn" = aws_sns_topic.order_events.arn
          }
        }
      }
    ]
  })
}

# SNS Topic Subscription to SQS Queue
resource "aws_sns_topic_subscription" "order_events_to_queue" {
  topic_arn = aws_sns_topic.order_events.arn
  protocol  = "sqs"
  endpoint  = aws_sqs_queue.order_queue.arn
}

# Outputs
output "sns_topic_arn" {
  description = "ARN of the SNS topic for order events"
  value       = aws_sns_topic.order_events.arn
}

output "sqs_queue_url" {
  description = "URL of the SQS queue for order processing"
  value       = aws_sqs_queue.order_queue.url
}

output "sqs_queue_arn" {
  description = "ARN of the SQS queue for order processing"
  value       = aws_sqs_queue.order_queue.arn
}
