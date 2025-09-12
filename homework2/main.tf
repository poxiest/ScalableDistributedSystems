# You probably want to keep your ip address a secret as well
variable "ssh_cidr" {
  type        = string
  description = "Your home IP in CIDR notation"
}

# name of the existing AWS key pair
variable "ssh_key_name" {
  type        = string
  description = "Name of your existing AWS key pair"
}

# The provider of your cloud service, in this case it is AWS. 
provider "aws" {
  region     = "us-east-1" # Which region you are working on
}

# Create Elastic IP
resource "aws_eip" "web_server_eip1" {
  domain = "vpc"  # Use "vpc" for VPC, omit for EC2-Classic
  
  # Optional: depends_on to ensure EC2 instance is created first
  depends_on = [aws_instance.demo-instance]
  
  tags = {
    Name = "web-server-elastic-ip"
  }
}

# Associate Elastic IP with EC2 instance
resource "aws_eip_association" "web_server_eip_association1" {
  instance_id   = aws_instance.demo-instance.id
  allocation_id = aws_eip.web_server_eip1.id
}

# Your ec2 instance
resource "aws_instance" "demo-instance" {
  ami                    = data.aws_ami.al2023.id
  instance_type          = "t2.micro"
  iam_instance_profile   = "LabInstanceProfile"
  vpc_security_group_ids = [aws_security_group.ssh.id]
  key_name               = var.ssh_key_name

  tags = {
    Name = "terraform-created-instance-:)"
  }
}

# Your security that grants ssh access from 
# your ip address to your ec2 instance
resource "aws_security_group" "ssh" {
  name        = "allow_ssh_from_me"
  description = "SSH from a single IP"
  ingress {
    description = "SSH"
    from_port   = 22
    to_port     = 22
    protocol    = "tcp"
    cidr_blocks = [var.ssh_cidr]
  }
  ingress {
    description = "Opening port to web server"
    from_port   = 8080
    to_port     = 8080
    protocol    = "tcp"
    cidr_blocks = [var.ssh_cidr]
  }
  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}

# latest Amazon Linux 2023 AMI
data "aws_ami" "al2023" {
  most_recent = true
  owners      = ["amazon"]
  filter {
    name   = "name"
    values = ["al2023-ami-*-x86_64-ebs"]
  }
}

output "ec2_public_dns" {
  value = aws_instance.demo-instance.public_dns
}

# Create Elastic IP
resource "aws_eip" "web_server_eip2" {
  domain = "vpc"  # Use "vpc" for VPC, omit for EC2-Classic
  
  # Optional: depends_on to ensure EC2 instance is created first
  depends_on = [aws_instance.demo-instance2]
  
  tags = {
    Name = "web-server-elastic-ip2"
  }
}

# Associate Elastic IP with EC2 instance
resource "aws_eip_association" "web_server_eip_association2" {
  instance_id   = aws_instance.demo-instance2.id
  allocation_id = aws_eip.web_server_eip2.id
}

# Your ec2 instance
resource "aws_instance" "demo-instance2" {
  ami                    = data.aws_ami.al2023.id
  instance_type          = "t2.micro"
  iam_instance_profile   = "LabInstanceProfile"
  vpc_security_group_ids = [aws_security_group.ssh.id]
  key_name               = var.ssh_key_name

  tags = {
    Name = "terraform-created-instance-2:))"
  }
}