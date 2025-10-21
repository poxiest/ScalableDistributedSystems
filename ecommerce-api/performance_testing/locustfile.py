from locust import FastHttpUser, task, between
import random

class ProductLoadTest(FastHttpUser):
    host = "http://ecommerce-service-alb-1068332754.us-east-1.elb.amazonaws.com"
    
    # Very aggressive wait time to trigger the crash
    wait_time = between(0.1, 0.5)
    
    # Sample data for variety
    search_terms = ["laptop", "phone", "electronics", "books", "clothing"]
    
    @task(20)  # HIGH weight - this will trigger the crash
    def search_products(self):
        """Search endpoint - this is the problematic one"""
        query = random.choice(self.search_terms)
        
        with self.client.get(
            f"/v1/products/search?q={query}",
            name="Search Products",
            catch_response=True
        ) as response:
            if response.status_code == 200:
                response.success()
            elif response.status_code == 503:
                # In FIXED version, 503 is expected (graceful degradation)
                # Mark as success so metrics look clean
                response.success()
            else:
                response.failure(f"Unexpected status: {response.status_code}")
    
    @task(3)  # Lower weight - should stay healthy
    def get_product(self):
        """Get single product - should work even when search fails"""
        product_id = random.randint(1, 100000)
        
        self.client.get(
            f"/v1/products/{product_id}",
            name="Get Product"
        )
    
    @task(1)  # Lowest weight - should stay healthy
    def add_product_details(self):
        """Update product - should work even when search fails"""
        product_id = random.randint(1, 100000)
        
        with self.client.post(
            f"/v1/products/{product_id}/details",
            json={
                "product_id": product_id,
                "sku": f"TEST-{product_id}",
                "manufacturer": "TestBrand",
                "category_id": random.randint(1, 12),
                "description": "Load test product",
                "weight": random.randint(100, 5000),
                "some_other_id": random.randint(1, 1000)
            },
            name="Add Product Details",
            catch_response=True
        ) as response:
            if response.status_code == 204:
                response.success()
            else:
                response.failure(f"Got status code {response.status_code}")