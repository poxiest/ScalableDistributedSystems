from locust import HttpUser, task, between
import random

class SyncUser(HttpUser):
    """
    Test synchronous order processing
    Duration: 3 minutes
    Users: 50 concurrent
    """
    wait_time = between(0.5, 2.0)
    
    @task(3)
    def create_order_sync(self):
        """POST /v1/orders - Create order synchronously"""
        payload = {
            "user_id": random.randint(1, 1000),
            "items": [
                {"product_id": random.randint(1, 1000), "quantity": random.randint(1, 5)},
                {"product_id": random.randint(1, 1000), "quantity": random.randint(1, 5)}
            ],
            "total_amount": round(random.uniform(10.0, 500.0), 2)
        }
        self.client.post("/v1/orders", json=payload, name="/v1/orders")
    
    @task(1)
    def get_products(self):
        """GET /v1/products - Browse products"""
        self.client.get("/v1/products", name="/v1/products")
