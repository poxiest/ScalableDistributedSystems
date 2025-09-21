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

# --- Networking ---

# Security group to allow SSH (port 22) and Web Traffic (port 8080)
resource "aws_security_group" "web_sg" {
  name        = "allow_ssh_and_web"
  description = "Allow SSH from my IP and web traffic on 8080"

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
    values = ["al2023-ami-*-x86_64"]
  }
}

# EC2 instance that runs our setup script
resource "aws_instance" "demo-instance" {
  ami                    = data.aws_ami.al2023.id
  instance_type          = "t2.micro"
  iam_instance_profile   = "LabInstanceProfile"
  vpc_security_group_ids = [aws_security_group.web_sg.id]
  key_name               = var.ssh_key_name

  # This is the key part: run the setup script at launch
  user_data = file("${path.module}/setup.sh")

  tags = {
    Name = "terraform-docker-instance"
  }
}

# --- Outputs ---

output "instance_public_ip" {
  description = "Public IP address of the EC2 instance. This will change on stop/start."
  value       = aws_instance.demo-instance.public_ip
}

output "instance_public_dns" {
  description = "Public DNS of the EC2 instance. This will change on stop/start."
  value       = aws_instance.demo-instance.public_dns
}