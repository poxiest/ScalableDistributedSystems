output "log_group_name" {
  value       = aws_cloudwatch_log_group.this.name
  description = "Name of the CloudWatch log group"
}

output "processor_log_group_name" {
  value       = aws_cloudwatch_log_group.processor.name
  description = "Name of the CloudWatch log group for processor"
}