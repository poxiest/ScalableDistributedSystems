# CloudWatch Log Group for API service
resource "aws_cloudwatch_log_group" "this" {
  name              = "/ecs/${var.service_name}"
  retention_in_days = var.retention_in_days
}

# NEW: CloudWatch Log Group for processor service
resource "aws_cloudwatch_log_group" "processor" {
  name              = "/ecs/${var.service_name}-processor"
  retention_in_days = var.retention_in_days
}