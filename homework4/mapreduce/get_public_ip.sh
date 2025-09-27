#!/bin/bash
CLUSTER_NAME="$1"

if [ -z "$CLUSTER_NAME" ]; then
    echo "Usage: $0 <cluster-name>"
    exit 1
fi

echo "--- Running Tasks and Public IPs in Cluster: $CLUSTER_NAME ---"

# 1. Get the list of all running task ARNs
TASK_ARNS=$(aws ecs list-tasks --cluster "$CLUSTER_NAME" --desired-status RUNNING --query 'taskArns[]' --output text)

# 2. Process tasks in a loop
for TASK_ARN in $TASK_ARNS; do
    # Extract the Task ID from the ARN for cleaner output
    TASK_ID=$(echo "$TASK_ARN" | awk -F/ '{print $NF}')

    # Describe the task to find the ENI ID
    ENI_ID=$(aws ecs describe-tasks \
        --cluster "$CLUSTER_NAME" \
        --tasks "$TASK_ARN" \
        --query 'tasks[0].attachments[0].details[?name==`networkInterfaceId`].value' \
        --output text 2>/dev/null)

    # Check if ENI ID was found
    if [ -n "$ENI_ID" ]; then
        # Use the ENI ID to get the Public IP from EC2
        PUBLIC_IP=$(aws ec2 describe-network-interfaces \
            --network-interface-ids "$ENI_ID" \
            --query 'NetworkInterfaces[0].Association.PublicIp' \
            --output text 2>/dev/null)
    else
        PUBLIC_IP="N/A (No ENI found or not Fargate/awsvpc)"
    fi

    echo "Task: $TASK_ID | IP: $PUBLIC_IP"
done
echo "---------------------------------------------------------"