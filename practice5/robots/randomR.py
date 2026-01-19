import requests
import random
import time
import sys
import threading

class RandomRobot:
    def __init__(self, baseUrl, username):
        self.baseUrl = baseUrl
        self.userKey = None
        self.pairs = []
        self.lots = {}
        self.username = username
    
    def api(self, method, endpoint, data=None):
        headers = {"Content-Type": "application/json"}
        if self.userKey:
            headers["X-USER-KEY"] = self.userKey
        try:
            if method == "GET":
                response = requests.get(f"{self.baseUrl}{endpoint}", headers=headers)
            elif method == "POST":
                response = requests.post(f"{self.baseUrl}{endpoint}", headers=headers, json=data)
            return response.json() if response.status_code == 200 else None
        except:
            return None
        
    def register(self):
        response = self.api("POST", "/user", {"username": self.username})
        if response:
            self.userKey = response["key"]
            return True
        return False
    
    def loadPairs(self):
        response = self.api("GET", "/pair")
        if response:
            self.pairs = response
            
    def loadLots(self):
        response = self.api("GET", "/lot")
        if response:
            for lot in response:
                self.lots[lot["lot_id"]] = lot["name"]
    
    def createOrder(self, pairId, quantity, price, orderType):
        return self.api("POST", "/order", {"pair_id": pairId, "quantity": quantity, "price": price, "type": orderType})
    
    def getPairName(self, pair):
        firstName = self.lots.get(pair["sale_lot_id"], "?")
        secondName = self.lots.get(pair["buy_lot_id"], "?")
        return f"{firstName}/{secondName}"
    
    def run(self, silent=False):
        if not self.register():
            if not silent:
                print(f"[{self.username}] Ошибка регистрации")
            return
        
        self.loadPairs()
        self.loadLots()
        
        if not self.pairs:
            if not silent:
                print(f"[{self.username}] Нет доступных пар")
            return
        
        if not silent:
            print(f"[{self.username}] Запущен")
        
        while True:
            try:
                pair = random.choice(self.pairs)
                pairId = pair["pair_id"]
                pairName = self.getPairName(pair)
                orderType = random.choice(["buy", "sell"])
                quantity = round(random.uniform(1, 50), 2)
                price = round(random.uniform(0.001, 0.1), 6)
                
                success = self.createOrder(pairId, quantity, price, orderType)
                
                if not silent:
                    action = "ПОКУПКА" if orderType == "buy" else "ПРОДАЖА"
                    status = "ОК" if success else "ОШИБКА"
                    print(f"[{self.username}] {action} {quantity} {pairName} по цене {price} [{status}]")
                
                time.sleep(1)
                
            except KeyboardInterrupt:
                break
            except Exception as error:
                if not silent:
                    print(f"[{self.username}] Ошибка: {error}")
                time.sleep(1)


def runBots(url, count):
    print(f"Запуск {count} ботов на {url}")
    print("-" * 50)
    threads = []
    for i in range(count):
        botName = f"РандомБот_{i + 1}"
        robot = RandomRobot(url, botName)
        thread = threading.Thread(target=robot.run, args=(True,))
        thread.daemon = True
        thread.start()
        threads.append(thread)
        print(f"Запущен: {botName}")
        time.sleep(0.1)
    print("-" * 50)
    print(f"Все {count} ботов работают.")
    try:
        while True:
            time.sleep(1)
    except KeyboardInterrupt:
        print("\nОстановка...")


if __name__ == "__main__":
    url = sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8080"
    if len(sys.argv) > 2 and sys.argv[2].isdigit():
        count = int(sys.argv[2])
        runBots(url, count)
    else:
        name = sys.argv[2] if len(sys.argv) > 2 else f"РандомБот_{random.randint(1000, 9999)}"
        RandomRobot(url, name).run()