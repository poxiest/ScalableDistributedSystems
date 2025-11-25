from locust import HttpUser, task, between, events
import random
import logging

# Stop after 3600 messages
TOTAL_MESSAGES = 3600
message_count = 0

@events.request.add_listener
def on_request(request_type, name, response_time, response_length, exception, **kwargs):
    global message_count
    if name == "/v1/orders/async" and exception is None:
        message_count += 1
        if message_count >= TOTAL_MESSAGES:
            logging.info(f"Reached {TOTAL_MESSAGES} messages. Stopping...")
            pass

class AsyncUser(HttpUser):
    """
    Test asynchronous order processing
    Target: 3600 messages
    Users: 50 concurrent
    """
    wait_time = between(0.1, 0.5)  # Faster for async
    
    @task
    def create_order_async(self):
        """POST /v1/orders/async - Create order asynchronously"""
        global message_count
        if message_count >= TOTAL_MESSAGES:
            self.environment.runner.quit()
            return

        payload = {
            "user_id": random.randint(1, 1000),
            "items": [
                {"product_id": random.randint(1, 1000), "quantity": random.randint(1, 5)},
                {"product_id": random.randint(1, 1000), "quantity": random.randint(1, 5)}
            ],
            "total_amount": round(random.uniform(10.0, 500.0), 2)
        }
        self.client.post("/v1/orders/async", json=payload, name="/v1/orders/async")
