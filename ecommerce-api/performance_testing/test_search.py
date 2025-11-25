from locust import HttpUser, task, between
import random

class SearchUser(HttpUser):
    """
    Test product search functionality
    Duration: 3 minutes
    Users: 50 concurrent
    """
    wait_time = between(0.1, 0.5)
    
    # Common search terms
    search_terms = [
        "techpro", "novastar", "primeedge", "quantum", "velocity",
        "nexus", "phoenix", "titan", "zenith", "fusion",
        "electronics", "books", "clothing", "sports", "toys"
    ]
    
    @task(5)
    def search_products(self):
        """GET /v1/products/search - Search with various queries"""
        query = random.choice(self.search_terms)
        self.client.get(f"/v1/products/search?q={query}", name="/v1/products/search")
    
    @task(1)
    def get_product(self):
        """GET /v1/products/{id} - Get specific product"""
        product_id = random.randint(1, 25000)
        self.client.get(f"/v1/products/{product_id}", name="/v1/products/[id]")
