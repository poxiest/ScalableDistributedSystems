from locust import FastHttpUser, task, between
import random

class OrderLoadTest(FastHttpUser):
    host = "http://ecommerce-service-alb-2019994063.us-east-1.elb.amazonaws.com"
    
    # Wait time between requests: 100-500ms as specified
    wait_time = between(0.1, 0.5)
    
    @task
    def create_order_sync(self):
        """POST /v1/orders/sync - Synchronous order processing"""
        
        # Generate random order data
        customer_id = random.randint(1, 10000)
        num_items = random.randint(1, 5)
        
        items = []
        for _ in range(num_items):
            items.append({
                "product_id": random.randint(1, 100000),
                "quantity": random.randint(1, 10),
                "price": round(random.uniform(5.0, 500.0), 2)
            })
        
        order_data = {
            "customer_id": customer_id,
            "items": items
        }
        
        with self.client.post(
            "/v1/orders/async",
            json=order_data,
            name="Create Order (Async)",
            catch_response=True,
            timeout=10
        ) as response:
            if response.status_code == 200 or response.status_code == 202:
                response.success()
            elif response.status_code == 503:
                # Service unavailable - system overloaded
                response.failure("Service Unavailable - System Overloaded")
            elif response.status_code == 500:
                response.failure("Internal Server Error")
            else:
                response.failure(f"Unexpected status: {response.status_code}")