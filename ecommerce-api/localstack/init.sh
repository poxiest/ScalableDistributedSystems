#!/bin/bash

set -e

echo "Waiting for LocalStack to be ready..."
until curl -s http://localstack:4566/_localstack/health | grep -q '"sns": "available"'; do
  echo "Waiting for SNS service..."
  sleep 2
done

until curl -s http://localstack:4566/_localstack/health | grep -q '"sqs": "available"'; do
  echo "Waiting for SQS service..."
  sleep 2
done

echo "LocalStack is ready!"

cd /etc/localstack/init/ready.d

echo "Initializing Terraform..."
terraform init

echo "Applying Terraform configuration..."
terraform apply -auto-approve

echo "Terraform resources created successfully!"

# Display outputs
echo "=== Resource Information ==="
terraform output

echo "LocalStack initialization complete!"
