import time
from locust import HttpUser, task, between

class QuickstartUser(HttpUser):
    host = "http://0.0.0.0:8080"
    # wait_time = between(1, 5)
    _album_id = 4

    @task(3)
    def get_albums(self):
        self.client.get("/albums", name="/albums GET")

    # @task
    # def view_items(self):
    #     for item_id in range(3):
    #         self.client.get(f"/albums/" + str(item_id+1), name="/albums/" + str(item_id+1))
    #         time.sleep(1)

    @task(1)
    def add_album(self):
        
        new_album_data = {
            "id": str(self.__class__._album_id),
            "title": "The Modern Sound of Betty Carter",
            "artist": "Betty Carter",
            "price": 49.99
        }
        
        self.client.post(
            "/albums", 
            json=new_album_data,
            name="/albums (POST)"
        )
        
        self.__class__._album_id += 1