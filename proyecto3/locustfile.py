from locust import HttpUser, task, between
import random
import datetime


class MilitaryTraffic(HttpUser):
    wait_time = between(0.1, 0.5)

    # Únicos 5 países aceptados por el enum Countries del .proto oficial (pág. 11)
    # Se repite "ESP" para que el país asignado al carnet 202500177 (terminación 7 = ESP) tenga alto tráfico
    countries = ["ESP", "ESP", "USA", "RUS", "CHN", "GTM"]

    @task
    def send_report(self):
        country = random.choice(self.countries)
        payload = {
            "country": country,
            "warplanes_in_air": random.randint(1, 50),
            "warships_in_water": random.randint(1, 30),
            "timestamp": datetime.datetime.now().isoformat() + "Z",
        }
        self.client.post("/grpc-202500177", json=payload)