import requests
import time
import sys
from collections import defaultdict

class Pistol:
    def __init__(self, baseUrl, username):
        self.baseUrl = baseUrl
        self.userKey = None
        self.pairs = []
        self.lots = {}
        self.username = username
        self.rubId = None
        self.priceHistory = defaultdict(list)
        self.maxHistory = 30
        self.profitThreshold = 0.15
        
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
    
    def loadData(self):
        lots = self.api("GET", "/lot") or []
        for lot in lots:
            self.lots[lot["lot_id"]] = lot["name"]
            if lot["name"] == "RUB":
                self.rubId = lot["lot_id"]
        self.pairs = self.api("GET", "/pair") or []
    
    def getBalance(self):
        balanceList = self.api("GET", "/balance") or []
        return {item["lot_id"]: item["quantity"] for item in balanceList}
    
    def getOrders(self):
        return self.api("GET", "/order") or []
    
    def createOrder(self, pairId, quantity, price, orderType):
        return self.api("POST", "/order", {"pair_id": pairId, "quantity": quantity, "price": price, "type": orderType})

    def addPrice(self, pairId, price):
        self.priceHistory[pairId].append(price)
        if len(self.priceHistory[pairId]) > self.maxHistory:
            self.priceHistory[pairId].pop(0)
    
    def getAvgPrice(self, pairId):
        prices = self.priceHistory[pairId]
        if len(prices) < 3:
            return 0
        return sum(prices) / len(prices)

    def printBalance(self, balance, startRub, action=""):
        currentRub = balance.get(self.rubId, 0)
        difference = currentRub - startRub
        sign = "+" if difference >= 0 else ""
        
        print(f"\n{'='*20}")
        if action:
            print(f">>> {action}")
        print(f"RUB: {currentRub:.2f} ({sign}{difference:.2f})")
        print("-"*50)
        for lotId, quantity in sorted(balance.items()):
            lotName = self.lots.get(lotId, "?")
            if quantity > 0.01:
                print(f"  {lotName}: {quantity:.2f}")
        print("="*20)

    def run(self):
        if not self.register():
            print("Ошибка регистрации")
            return
        
        self.loadData()
        
        if not self.rubId:
            print("RUB не найден")
            return
        
        rubPairs = []
        for pair in self.pairs:
            pairId = pair["pair_id"]
            firstLotId = pair["sale_lot_id"]
            secondLotId = pair["buy_lot_id"]
            
            if firstLotId != self.rubId and secondLotId != self.rubId:
                continue
            
            if firstLotId == self.rubId:
                rubPairs.append({
                    "pairId": pairId,
                    "otherLotId": secondLotId,
                    "otherLotName": self.lots.get(secondLotId, "?"),
                    "orderType": "buy",
                    "lookForType": "sell"
                })
            else:
                rubPairs.append({
                    "pairId": pairId,
                    "otherLotId": firstLotId,
                    "otherLotName": self.lots.get(firstLotId, "?"),
                    "orderType": "sell",
                    "lookForType": "buy"
                }) 
        for rubPair in rubPairs:
            print(f"  - {rubPair['otherLotName']} -> RUB")  
        iteration = 0
        startRub = self.getBalance().get(self.rubId, 0)
        lastRub = startRub  
        self.printBalance(self.getBalance(), startRub, "СТАРТ!!!!") 
        while True:
            try:
                allOrders = self.getOrders()
                balance = self.getBalance()           
                openOrders = [order for order in allOrders if order["closed"] == ""]           
                for rubPair in rubPairs:
                    pairId = rubPair["pairId"]
                    otherLotId = rubPair["otherLotId"]
                    orderType = rubPair["orderType"]
                    lookForType = rubPair["lookForType"]             
                    myOtherBalance = balance.get(otherLotId, 0)
                    if myOtherBalance < 1:
                        continue              
                    matchingOrders = [order for order in openOrders if order["pair_id"] == pairId and order["type"] == lookForType]              
                    if not matchingOrders:
                        continue                 
                    for matchingOrder in matchingOrders:
                        self.addPrice(pairId, matchingOrder["price"])            
                    if lookForType == "buy":
                        matchingOrders.sort(key=lambda order: -order["price"])
                    else:
                        matchingOrders.sort(key=lambda order: order["price"])                  
                    bestPrice = matchingOrders[0]["price"]
                    bestQuantity = matchingOrders[0]["quantity"]
                    averagePrice = self.getAvgPrice(pairId)                   
                    shouldTrade = False                   
                    if lookForType == "buy":
                        if averagePrice > 0 and bestPrice >= averagePrice * (1 + self.profitThreshold):
                            shouldTrade = True
                        elif averagePrice > 0 and bestPrice >= averagePrice * 0.95:
                            shouldTrade = True
                        elif averagePrice == 0:
                            shouldTrade = True
                    else:
                        if averagePrice > 0 and bestPrice <= averagePrice * (1 - self.profitThreshold):
                            shouldTrade = True
                        elif averagePrice > 0 and bestPrice <= averagePrice * 1.05:
                            shouldTrade = True
                        elif averagePrice == 0:
                            shouldTrade = True
                    
                    if shouldTrade:
                        if orderType == "sell":
                            quantity = min(myOtherBalance * 0.7, bestQuantity)
                        else:
                            quantity = min(bestQuantity, myOtherBalance / bestPrice * 0.7) if bestPrice > 0 else 0
                        if quantity > 0.1:
                            self.createOrder(pairId, round(quantity, 2), round(bestPrice, 6), orderType)
                
                newBalance = self.getBalance()
                newRub = newBalance.get(self.rubId, 0)
                if abs(newRub - lastRub) > 0.01:
                    self.printBalance(newBalance, startRub, "ИЗМЕНЕНИЕ БАЛАНСА!!!")
                    lastRub = newRub               
                iteration += 1
                time.sleep(0.12)
                
            except KeyboardInterrupt:
                finalBalance = self.getBalance()
                finalRub = finalBalance.get(self.rubId, 0)
                difference = finalRub - startRub
                sign = "+" if difference >= 0 else ""
                print(f"\n\n{':)(:'*20}")
                print(f"ФИНИШ")
                print(f"RUB: {startRub:.2f} -> {finalRub:.2f} ({sign}{difference:.2f})")
                print(f"{':)(:'*20}")
                break
            except Exception as error:
                print(f"Ошибка: {error}")
                time.sleep(0.5)

if __name__ == "__main__":
    url = sys.argv[1] if len(sys.argv) > 1 else "http://localhost:8080"
    name = sys.argv[2] if len(sys.argv) > 2 else "Пистолет"
    Pistol(url, name).run()