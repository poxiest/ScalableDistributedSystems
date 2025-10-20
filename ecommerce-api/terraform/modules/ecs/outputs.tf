output "cluster_name" {
  value       = aws_ecs_cluster.this.name
  description = "Name of the ECS cluster"
}

output "cluster_id" {
  value       = aws_ecs_cluster.this.id
  description = "ID of the ECS cluster"
}

output "service_name" {
  value       = aws_ecs_service.this.name
  description = "Name of the ECS service"
}

output "service_id" {
  value       = aws_ecs_service.this.id
  description = "ID of the ECS service"
}

output "alb_dns_name" {
  value       = aws_lb.this.dns_name
  description = "DNS name of the load balancer"
}

output "alb_arn" {
  value       = aws_lb.this.arn
  description = "ARN of the load balancer"
}

output "target_group_arn" {
  value       = aws_lb_target_group.this.arn
  description = "ARN of the target group"
}