output "sns_topic_arn" {
  value       = aws_sns_topic.order_processing.arn
  description = "ARN of the SNS topic for order processing"
}

output "sqs_queue_url" {
  value       = aws_sqs_queue.order_processing.url
  description = "URL of the SQS queue for order processing"
}

output "sqs_queue_arn" {
  value       = aws_sqs_queue.order_processing.arn
  description = "ARN of the SQS queue for order processing"
}