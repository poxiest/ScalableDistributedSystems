# Task Definition for Order Processor
resource "aws_ecs_task_definition" "processor" {
  family                   = "${var.service_name}-task"
  network_mode             = "awsvpc"
  requires_compatibilities = ["FARGATE"]
  cpu                      = var.cpu
  memory                   = var.memory
  execution_role_arn       = var.execution_role_arn
  task_role_arn            = var.task_role_arn
  
  container_definitions = jsonencode([{
    name      = "${var.service_name}-container"
    image     = var.image
    essential = true
    
    # Environment variables for SNS/SQS
    environment = [
      {
        name  = "SNS_TOPIC_ARN"
        value = var.sns_topic_arn
      },
      {
        name  = "SQS_QUEUE_URL"
        value = var.sqs_queue_url
      }
    ]
    
    logConfiguration = {
      logDriver = "awslogs"
      options = {
        "awslogs-group"         = var.log_group_name
        "awslogs-region"        = var.region
        "awslogs-stream-prefix" = "processor"
      }
    }
    
    # Command to run the processor
    command = var.container_command
  }])
}

# ECS Service for Order Processor (no load balancer)
resource "aws_ecs_service" "processor" {
  name            = var.service_name
  cluster         = var.cluster_id
  task_definition = aws_ecs_task_definition.processor.arn
  desired_count   = var.ecs_count
  launch_type     = "FARGATE"
  
  network_configuration {
    subnets          = var.subnet_ids
    security_groups  = var.security_group_ids
    assign_public_ip = true
  }
}