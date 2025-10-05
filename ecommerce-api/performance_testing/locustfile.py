from time import time
from locust import FastHttpUser, task, between
import random

class ProductLoadTest(FastHttpUser):
    host = "http://3.236.110.48:8080"
    # wait_time = between(1, )
    
    @task(10)
    def update_product(self):
        product_id = random.randint(1, 100)
        with self.client.post(f"/v1/products/{product_id}/details",
            json={
                "product_id": product_id,
                "sku": f"SKU-{product_id}-{random.randint(1000,9999)}",
                "manufacturer": "Test Corp",
                "category_id": random.randint(1, 10),
                "weight": random.randint(100, 5000),
                "some_other_id": random.randint(1, 100)
            },
            name="Products POST",
            catch_response=True) as response:
            if response.status_code == 204:
                response.success()
            else:
                response.failure(f"Got status code {response.status_code}")

    @task(90)
    def continuous_reads(self):
        # Flood with reads
        self.client.get(f"/v1/products/{random.randint(1, 10)}", name="Products GET")
