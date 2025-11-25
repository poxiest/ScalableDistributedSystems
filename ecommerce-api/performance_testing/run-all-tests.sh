#!/bin/bash

# Master Test Script for LocalStack and AWS
# Usage: ./run-all-tests.sh <environment>
# Example: ./run-all-tests.sh localstack
#          ./run-all-tests.sh aws <aws-ip>

set -e

ENVIRONMENT=${1:-localstack}
AWS_IP=${2:-}

# Configuration
if [ "$ENVIRONMENT" = "localstack" ]; then
    HOST="http://localhost:8080"
    ENV_NAME="LocalStack"
elif [ "$ENVIRONMENT" = "aws" ]; then
    if [ -z "$AWS_IP" ]; then
        echo "Error: AWS IP required for AWS testing"
        echo "Usage: ./run-all-tests.sh aws <aws-ip>"
        exit 1
    fi
    HOST="http://$AWS_IP"
    ENV_NAME="AWS"
else
    echo "Error: Invalid environment. Use 'localstack' or 'aws'"
    exit 1
fi

RESULTS_DIR="results_${ENVIRONMENT}"
USERS=50
SYNC_DURATION="3m"
SEARCH_DURATION="3m"

echo "=========================================="
echo "Performance Testing: $ENV_NAME"
echo "=========================================="
echo "Host: $HOST"
echo "Results directory: $RESULTS_DIR"
echo ""

# Create results directory
mkdir -p "$RESULTS_DIR"

# Check if host is accessible
echo "Checking if $HOST is accessible..."
if ! curl -s -f "$HOST/health" > /dev/null; then
    echo "❌ Error: Cannot reach $HOST/health"
    echo "Please ensure the service is running"
    exit 1
fi
echo "✅ Host is accessible"
echo ""

# Test 1: Sync Orders (3 minutes)
echo "=========================================="
echo "Test 1: Sync Orders + Product GET"
echo "=========================================="
echo "Duration: $SYNC_DURATION"
echo "Users: $USERS"
echo "Running..."

locust -f test_sync.py \
    --host="$HOST" \
    --users=$USERS \
    --spawn-rate=10 \
    --run-time=$SYNC_DURATION \
    --headless \
    --csv="$RESULTS_DIR/sync" \
    --html="$RESULTS_DIR/sync.html" \
    --loglevel=WARNING

echo "✅ Sync test completed"
echo ""

# Test 2: Async Orders (3600 messages)
echo "=========================================="
echo "Test 2: Async Orders (3600 messages)"
echo "=========================================="
echo "Target: 3600 messages"
echo "Users: $USERS"
echo "Running..."

locust -f test_async.py \
    --host="$HOST" \
    --users=$USERS \
    --spawn-rate=10 \
    --headless \
    --csv="$RESULTS_DIR/async" \
    --html="$RESULTS_DIR/async.html" \
    --loglevel=WARNING

echo "✅ Async test completed"
echo ""

# Test 3: Search (3 minutes)
echo "=========================================="
echo "Test 3: Product Search"
echo "=========================================="
echo "Duration: $SEARCH_DURATION"
echo "Users: $USERS"
echo "Running..."

locust -f test_search.py \
    --host="$HOST" \
    --users=$USERS \
    --spawn-rate=10 \
    --run-time=$SEARCH_DURATION \
    --headless \
    --csv="$RESULTS_DIR/search" \
    --html="$RESULTS_DIR/search.html" \
    --loglevel=WARNING

echo "✅ Search test completed"
echo ""

# Generate summary
echo "=========================================="
echo "Test Summary"
echo "=========================================="
echo "Environment: $ENV_NAME"
echo "Results saved to: $RESULTS_DIR/"
echo ""
echo "Files generated:"
echo "  - ${RESULTS_DIR}/sync_stats.csv"
echo "  - ${RESULTS_DIR}/sync.html"
echo "  - ${RESULTS_DIR}/async_stats.csv"
echo "  - ${RESULTS_DIR}/async.html"
echo "  - ${RESULTS_DIR}/search_stats.csv"
echo "  - ${RESULTS_DIR}/search.html"
echo ""
echo "Next steps:"
echo "  1. Open HTML reports in browser"
echo "  2. Run: python3 generate_report.py $ENVIRONMENT"
echo "  3. View comparison charts and CSV"
echo ""
echo "✅ All tests completed successfully!"
