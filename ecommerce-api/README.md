# E-commerce API

A RESTful API service for managing products with infrastructure deployed on AWS ECS using Terraform.

## Table of Contents
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Quick Start](#quick-start)
- [Infrastructure Deployment](#infrastructure-deployment)
- [API Documentation](#api-documentation)
- [Export Postman](#postman-collection)

## Project Structure

```
cd ecommerce-api
.
├── src/
│   ├── server/
│   │   └── main.go              # Application entry point
│   ├── handlers/
│   │   └── product.go           # HTTP request handlers
│   ├── services/
│   │   └── product.go           # Business logic layer
│   ├── models/
│   │   └── product.go           # Data models
│   ├── Dockerfile               # Docker container definition
│   ├── go.mod                   # Go module dependencies
│   └── go.sum                   # Go module checksums
├── terraform/
│   ├── main.tf                  # Main Terraform configuration
│   ├── variables.tf             # Terraform variables
│   ├── outputs.tf               # Terraform outputs
│   ├── provider.tf              # AWS provider configuration
│   └── modules/
│       ├── network/             # VPC, Subnets, Security Groups
│       ├── ecr/                 # Elastic Container Registry
│       ├── ecs/                 # ECS Cluster, Service, Task
│       └── logging/             # CloudWatch Logs
├── docs/
│   └── images/                  # Images
├── performance_testing          # Locust test
│   └── locustfile.py            
├── api.yaml                     # API spec file
└── README.md                    # This file
```

## Prerequisites

- **Go** 1.23.0 or higher
- **Docker** 20.10 or higher
- **Docker Compose** (for LocalStack development)
  - Install: `brew install docker-compose` (macOS) or see [Docker Compose installation](https://docs.docker.com/compose/install/)
- **Terraform** 1.5.0 or higher (for LocalStack and AWS deployments)
- **AWS CLI** configured with appropriate credentials (for AWS deployments only)
- **Git** for version control


## Quick Start

### Local Development

1. **Clone the repository:**
```bash
git clone <repository-url>
cd ecommerce-api
```

2. **Install Go dependencies:**
```bash
cd src
go mod download
```

3. **Run locally:**
```bash
go run server/main.go
```
The server will start on `http://localhost:8080`

4. **Building for Different Architectures:**
```bash
# Linux AMD64
GOOS=linux GOARCH=amd64 go build -o main server/main.go

# Mac M1/M2 (ARM64)
GOOS=darwin GOARCH=arm64 go build -o main server/main.go
```

### LocalStack Development (Recommended)

Run the entire application stack locally with AWS service emulation using Docker Compose.

1. **Start all services:**
```bash
docker-compose up -d
```

This will start:
- **LocalStack** - AWS service emulation (SNS, SQS)
- **API** - E-commerce API server on port 8080
- **Processor** - Background worker for async order processing

2. **Check service health:**
```bash
docker-compose ps
```

3. **View logs:**
```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f api
docker-compose logs -f processor
docker-compose logs -f localstack
```

4. **Test the API:**
```bash
# Health check
curl http://localhost:8080/health

# Get product
curl http://localhost:8080/v1/products/1

# Create async order (will be processed by the worker)
curl -X POST http://ecommerce-service-api-alb-1923201049.us-east-1.elb.amazonaws.com/v1/orders/async \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": 123,
    "items": [
      {"product_id": 1, "quantity": 2, "price": 29.99}
    ]
  }'

# Create sync order (blocks until payment verified)
curl -X POST http://localhost:8080/v1/orders/sync \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": 456,
    "items": [
      {"product_id": 2, "quantity": 1, "price": 49.99}
    ]
  }'
```

5. **Verify async processing:**
```bash
# Watch processor logs to see order processing
docker-compose logs -f processor
```

6. **Stop all services:**
```bash
docker-compose down
```

7. **Clean up volumes:**
```bash
docker-compose down -v
```

### Docker Development (Without LocalStack)

1. **Build Docker image:**
```bash
cd src
docker build -t ecommerce-api:latest .
```

2. **Run Docker container:**
```bash
docker run -p 8080:8080 ecommerce-api:latest
```

Note: Without LocalStack, async order endpoints will not work as SNS/SQS are not available.


## Infrastructure Deployment

### AWS Setup

1. **Configure AWS credentials:**
```bash
aws configure
# Enter your AWS Access Key ID
# Enter your AWS Secret Access Key
# Enter your preferred region (e.g., us-east-1)

# if using Vocareum labs
aws configure set aws_session_token <session_token>
```

### Deploy Infrastructure

1. **Change variables.tf if required:**
```
Make sure to change variables inside variables.tf based on the need.
for eg: AWS region, Cluster name, Service name, etc.
```

2. **Initialize Terraform:**
```bash
cd terraform
terraform init
```

3. **Plan the deployment:**
```bash
terraform plan
```

4. **Apply the infrastructure:**
```bash
terraform apply
```
Type `yes` when prompted to confirm.

4. **Get the Public URL:**
```bash
aws ec2 describe-network-interfaces \
--network-interface-ids $(
    aws ecs describe-tasks \
    --cluster $(terraform output -raw ecs_cluster_name) \
    --tasks $(
        aws ecs list-tasks \
        --cluster $(terraform output -raw ecs_cluster_name) \
        --service-name $(terraform output -raw ecs_service_name) \
        --query 'taskArns[0]' --output text
    ) \
    --query "tasks[0].attachments[0].details[?name=='networkInterfaceId'].value" \
    --output text
) \
--query 'NetworkInterfaces[0].Association.PublicIp' \
--output text
```

## API Documentation

### Base URL
- **Local:** `http://localhost:8080/v1`
- **AWS:** `http://<public-ip>/v1`

### Health Check
```bash
curl -X GET http://localhost:8080/health
```

### Endpoints

#### 1. Get Product by ID
Retrieve a product's details using its unique identifier.

**Endpoint:** `GET /v1/products/{productId}`

**Request:**
```bash
curl -X GET http://localhost:8080/v1/products/1
```

**Response Codes:**

##### 200 OK - Product Found
```json
{
  "product_id": 1,
  "sku": "ABC-123-XYZ",
  "manufacturer": "Acme Corporation",
  "category_id": 456,
  "weight": 1250,
  "some_other_id": 789
}
```

##### 404 Not Found - Product Doesn't Exist
```bash
curl -X GET http://localhost:8080/v1/products/2
```
```json
{
  "error": "PRODUCT_NOT_FOUND",
  "message": "Product not found",
  "details": "product with ID 2 not found"
}
```

##### 400 Bad Request - Invalid Product ID
```bash
curl -X GET http://localhost:8080/v1/products/abc
```
```json
{
  "error": "INVALID_PRODUCT_ID",
  "message": "Invalid product ID format",
  "details": "Product ID must be a positive integer"
}
```

#### 2. Add/Update Product Details
Add or update detailed information for a specific product.

**Endpoint:** `POST /v1/products/{productId}/details`

**Request:**
```bash
curl -X POST http://localhost:8080/v1/products/1/details \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": 1,
    "sku": "TEST-SKU-001",
    "manufacturer": "Test Corporation",
    "category_id": 1,
    "weight": 500,
    "some_other_id": 1
  }'
```

**Response Codes:**

##### 204 No Content - Success
```bash
# No response body - HTTP 204
```

##### 400 Bad Request - Invalid Input Data
```bash
curl -X POST http://localhost:8080/v1/products/1/details \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": 1,
    "sku": "",
    "manufacturer": "Test"
  }'
```
```json
{
  "error": "INVALID_INPUT",
  "message": "Invalid input data",
  "details": "Key: 'Product.SKU' Error:Field validation for 'SKU' failed on the 'required' tag"
}
```

##### 400 Bad Request - Invalid Product ID in Path
```bash
curl -X POST http://localhost:8080/v1/products/-1/details \
  -H "Content-Type: application/json" \
  -d '{
    "product_id": 2,
    "sku": "Second Product",
    "manufacturer": "Acme",
    "category_id": 456,
    "weight": 1250,
    "some_other_id": 789
  }'
```
```json
{
  "error": "INVALID_PRODUCT_ID",
  "message": "Invalid product ID format",
  "details": "Product ID must be a positive integer"
}
```

##### 500 Internal Server Error
```json
{
  "error": "INTERNAL_ERROR",
  "message": "Failed to add product details",
  "details": "Internal server error occurred"
}
```

## API Response Screenshots

The following screenshots demonstrate all API response codes using Postman:

### Success Responses

#### 200 OK - Product Retrieved Successfully
![GET Success - 200 OK](docs/images/GET200.png)
- **Request:** `GET /v1/products/2`
- **Response:** Product details returned in JSON format

#### 204 No Content - Product Added Successfully  
![POST Success - 204 No Content](docs/images/POST204.png)
- **Request:** `POST /v1/products/2/details`
- **Response:** No body returned, status 204

### Error Responses

#### 404 Not Found - Product Not Found
![GET Error - 404 Not Found](docs/images/GET404.png)
- **Request:** `GET /v1/products/2` (when product doesn't exist)
- **Response:** Error message with details

#### 400 Bad Request - Invalid Product ID
![POST Error - 400 Bad Request](docs/images/POST400.png)
- **Request:** `POST /v1/products/-1/details`
- **Response:** Validation error for negative product ID

### Postman Collection

Import the included `api.yaml` file into Postman:
1. Open Postman
2. Click Import → File → Upload `api.yaml`
3. Use the generated collection to test all endpoints

## LocalStack Troubleshooting

### LocalStack Not Starting

If LocalStack fails to start:
```bash
# Check Docker is running
docker ps

# View LocalStack logs
docker-compose logs localstack

# Restart LocalStack
docker-compose restart localstack
```

### Terraform Resources Not Created

If SNS/SQS resources are not created:
```bash
# Check LocalStack health
curl http://localhost:4566/_localstack/health

# Manually run Terraform
docker-compose exec localstack sh
cd /etc/localstack/init/ready.d
terraform init
terraform apply -auto-approve
```

### API Cannot Connect to LocalStack

Ensure services are on the same network:
```bash
# Check network
docker network ls
docker network inspect ecommerce-api_ecommerce-network

# Verify environment variables
docker-compose exec api env | grep AWS
```

### Processor Not Receiving Messages

Check the processor logs and SQS queue:
```bash
# View processor logs
docker-compose logs -f processor

# Check SQS queue (from within LocalStack)
docker-compose exec localstack awslocal sqs receive-message \
  --queue-url http://localhost:4566/000000000000/order-queue
```

### Port Conflicts

If port 4566 or 8080 is already in use:
```bash
# Find process using port
lsof -i :4566
lsof -i :8080

# Kill the process or change ports in docker-compose.yml
```

## Cleanup


To destroy all AWS infrastructure:
```bash
cd terraform
terraform destroy
```
Type `yes` when prompted.

## Contact

API Support: rameshbabu.s@northeastern.edu




<!-- POST is for new addition 
204 – created 
400 – If validation failed
404 – Not applicable for POST 
500 – Internal Server Error 

PUT is for update 
204 – Updated 
400 – If validation failed
404 – If product not found
500 – Internal Server Error -->
