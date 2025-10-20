output "vpc_id" {
  value       = data.aws_vpc.default.id
  description = "The ID of the VPC"
}

output "subnet_ids" {
  value       = data.aws_subnets.default.ids
  description = "The IDs of the subnets"
}

output "security_group_id" {
  value       = aws_security_group.this.id
  description = "The ID of the ECS security group"
}

output "alb_security_group_id" {
  value       = aws_security_group.alb.id
  description = "The ID of the ALB security group"
}