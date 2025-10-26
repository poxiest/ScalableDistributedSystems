# Wire together modules: network, ecr, logging, sns_sqs, ecs_api, ecs_processor
module "network" {
  source         = "./modules/network"
  service_name   = var.service_name
  container_port = var.container_port
}

module "ecr" {
  source          = "./modules/ecr"
  repository_name = var.ecr_repository_name
}

module "logging" {
  source            = "./modules/logging"
  service_name      = var.service_name
  retention_in_days = var.log_retention_days
}

module "sns_sqs" {
  source       = "./modules/sns_sqs"
  service_name = var.service_name
}

# Reuse an existing IAM role for ECS tasks
data "aws_iam_role" "lab_role" {
  name = "LabRole"
}

# TASK 1: API Service (Order Receiver) - Handles /sync and /async endpoints
# This publishes to SNS when orders come in via /async
module "ecs" {
  source                = "./modules/ecs"
  service_name          = "${var.service_name}-api"
  image                 = "${module.ecr.repository_url}:latest"
  container_port        = var.container_port
  subnet_ids            = module.network.subnet_ids
  security_group_ids    = [module.network.security_group_id]
  execution_role_arn    = data.aws_iam_role.lab_role.arn
  task_role_arn         = data.aws_iam_role.lab_role.arn
  log_group_name        = module.logging.log_group_name
  ecs_count             = 1  # 1 task for API
  region                = var.aws_region
  vpc_id                = module.network.vpc_id
  alb_security_group_id = module.network.alb_security_group_id
  public_subnet_ids     = module.network.subnet_ids
  health_check_path     = var.health_check_path
  
  # Pass SNS/SQS configuration
  sns_topic_arn = module.sns_sqs.sns_topic_arn
  sqs_queue_url = module.sns_sqs.sqs_queue_url
  
  cpu    = "256"
  memory = "512"
}

# TASK 2: Order Processor (Background Worker) - Polls SQS and processes orders
# This continuously polls SQS queue and processes payment verification
module "ecs_processor" {
  source             = "./modules/ecs_processor"
  service_name       = "${var.service_name}-processor"
  image              = "${module.ecr.repository_url}:latest"
  subnet_ids         = module.network.subnet_ids
  security_group_ids = [module.network.security_group_id]
  execution_role_arn = data.aws_iam_role.lab_role.arn
  task_role_arn      = data.aws_iam_role.lab_role.arn
  log_group_name     = module.logging.processor_log_group_name
  ecs_count          = 1  # 1 worker goroutine to start
  region             = var.aws_region
  
  # Pass SNS/SQS configuration
  sns_topic_arn = module.sns_sqs.sns_topic_arn
  sqs_queue_url = module.sns_sqs.sqs_queue_url
  
  # Run the processor binary
  container_command = ["./processor"]
  
  # Use the cluster from the API module
  cluster_id = module.ecs.cluster_id
  
  cpu    = "256"
  memory = "512"
}

# Build & push the Go app image into ECR
# This image contains BOTH binaries: ./main (API) and ./processor (worker)
resource "docker_image" "app" {
  name = "${module.ecr.repository_url}:latest"
  build {
    context = "../src"
  }
}

resource "docker_registry_image" "app" {
  name = docker_image.app.name
}

# Output the ALB DNS name so you can access your application
output "alb_url" {
  value       = "http://${module.ecs.alb_dns_name}"
  description = "URL to access the application"
}