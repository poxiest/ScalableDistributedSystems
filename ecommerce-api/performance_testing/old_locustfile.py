from time import time
from locust import FastHttpUser, task, between
import random

class ProductLoadTest(FastHttpUser):
    host = "http://alb-ecommerce-app-1773614737.us-east-1.elb.amazonaws.com"
    # wait_time = between(1, )
    
    # @task(10)
    # def update_product(self):
    #     product_id = random.randint(1, 100)
    #     with self.client.post(f"/v1/products/{product_id}/details",
    #         json={
    #             "product_id": product_id,
    #             "sku": f"SKU-{product_id}-{random.randint(1000,9999)}",
    #             "manufacturer": "Test Corp",
    #             "category_id": random.randint(1, 10),
    #             "weight": random.randint(100, 5000),
    #             "some_other_id": random.randint(1, 100)
    #         },
    #         name="Products POST",
    #         catch_response=True) as response:
    #         if response.status_code == 204:
    #             response.success()
    #         else:
    #             response.failure(f"Got status code {response.status_code}")

    # @task(90)
    # def continuous_reads(self):
    #     # Flood with reads
    #     self.client.get(f"/v1/products/{random.randint(1, 10)}", name="Products GET")
    
    # Sample search terms for variety in load testing
    search_terms = [
        "product", "electronics", "books", "home", "clothing", 
        "sports", "toys", "automotive", "health", "beauty", 
        "food", "music", "office", "garden"
    ]
    
    brands = [
        "techpro", "novastar", "primeedge", "quantum", "velocity",
        "nexus", "phoenix", "titan", "zenith", "fusion",
        "eclipse", "horizon", "apex", "vortex", "pulse"
    ]
    
    categories = [
        "electronics", "books", "home", "clothing", "sports",
        "toys", "automotive", "health", "beauty", "food", 
        "music", "office"
    ]
    
    @task(1)
    def search_with_comma_separated(self):
        """Search with comma-separated values in q parameter"""
        terms = random.sample(self.search_terms, 2)
        query = ",".join(terms)
        self.client.get(f"/v1/products/search?q={query}", 
                       name="/v1/products/search?q=[multiple_terms]")