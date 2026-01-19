package main

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"sync"
	"time"
)

type Handler struct {
	db     *DBClient
	config *Config
	mutex  sync.Mutex
}

func NewHandler(db *DBClient, config *Config) *Handler {
	return &Handler{db: db, config: config}
}

func (h *Handler) generateKey() string {
	data := fmt.Sprintf("%d%d", time.Now().UnixNano(), rand.Int())
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

func (h *Handler) InitializeLots() error {
	for _, lotName := range h.config.Lots {
		_, err := h.db.Insert("lot", fmt.Sprintf("%s", lotName))
		if err != nil {
			return err
		}
	}
	return nil
}

func (h *Handler) InitializePairs() error {
	lots, err := h.db.Select("lot.lot_pk, lot.name", "lot", "")
	if err != nil {
		return err
	}

	var lotIDs []string
	for _, lot := range lots {
		lotIDs = append(lotIDs, lot["lot.lot_pk"])
	}

	for i := 0; i < len(lotIDs); i++ {
		for j := i + 1; j < len(lotIDs); j++ {
			_, err := h.db.Insert("pair", fmt.Sprintf("%s, %s", lotIDs[i], lotIDs[j]))
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (h *Handler) CheckLotsExist() bool {
	lots, err := h.db.Select("lot.lot_pk, lot.name", "lot", "")
	if err != nil {
		return false
	}
	return len(lots) >= len(h.config.Lots)
}

func (h *Handler) CheckPairsExist() bool {
	pairs, err := h.db.Select("pair.pair_pk, pair.first_lot_id, pair.second_lot_id", "pair", "")
	if err != nil {
		return false
	}
	expectedPairs := len(h.config.Lots) * (len(h.config.Lots) - 1) / 2
	return len(pairs) >= expectedPairs
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "неверный формат запроса", http.StatusBadRequest)
		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	userKey := h.generateKey()

	_, err := h.db.Insert("user", fmt.Sprintf("%s, %s", req.Username, userKey))
	if err != nil {
		http.Error(w, "ошибка создания пользователя", http.StatusInternalServerError)
		return
	}

	users, err := h.db.Select("user.user_pk, user.username, user.key", "user", fmt.Sprintf("user.key = %s", userKey))
	if err != nil || len(users) == 0 {
		http.Error(w, "ошибка получения пользователя", http.StatusInternalServerError)
		return
	}

	userID := users[0]["user.user_pk"]

	lots, _ := h.db.Select("lot.lot_pk, lot.name", "lot", "")
	for _, lot := range lots {
		lotID := lot["lot.lot_pk"]
		h.db.Insert("user_lot", fmt.Sprintf("%s, %s, 1000", userID, lotID))
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(CreateUserResponse{Key: userKey})
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	userKey := r.Header.Get("X-USER-KEY")
	if userKey == "" {
		http.Error(w, "требуется ключ пользователя", http.StatusUnauthorized)
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "неверный формат запроса", http.StatusBadRequest)
		return
	}

	if req.Type != "buy" && req.Type != "sell" {
		http.Error(w, "неверный тип ордера", http.StatusBadRequest)
		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	users, err := h.db.Select("user.user_pk", "user", fmt.Sprintf("user.key = %s", userKey))
	if err != nil || len(users) == 0 {
		http.Error(w, "пользователь не найден", http.StatusUnauthorized)
		return
	}
	userID := users[0]["user.user_pk"]

	pairs, err := h.db.Select("pair.pair_pk, pair.first_lot_id, pair.second_lot_id", "pair", fmt.Sprintf("pair.pair_pk = %d", req.PairID))
	if err != nil || len(pairs) == 0 {
		http.Error(w, "пара не найдена", http.StatusBadRequest)
		return
	}

	firstLotID := pairs[0]["pair.first_lot_id"]
	secondLotID := pairs[0]["pair.second_lot_id"]

	var lotToDeduct string
	var deductAmount float64

	if req.Type == "buy" {
		lotToDeduct = secondLotID
		deductAmount = req.Quantity * req.Price
	} else {
		lotToDeduct = firstLotID
		deductAmount = req.Quantity
	}

	balances, err := h.db.Select("user_lot.user_lot_pk, user_lot.quantity", "user_lot",
		fmt.Sprintf("user_lot.user_id = %s AND user_lot.lot_id = %s", userID, lotToDeduct))
	if err != nil || len(balances) == 0 {
		http.Error(w, "недостаточно средств", http.StatusBadRequest)
		return
	}

	currentBalance, _ := strconv.ParseFloat(balances[0]["user_lot.quantity"], 64)
	if currentBalance < deductAmount {
		http.Error(w, "недостаточно средств", http.StatusBadRequest)
		return
	}

	balancePK := balances[0]["user_lot.user_lot_pk"]
	newBalance := currentBalance - deductAmount
	h.db.Delete("user_lot", fmt.Sprintf("user_lot.user_lot_pk = %s", balancePK))
	h.db.Insert("user_lot", fmt.Sprintf("%s, %s, %f", userID, lotToDeduct, newBalance))

	reverseType := "sell"
	if req.Type == "sell" {
		reverseType = "buy"
	}

	allOrders, _ := h.db.Select("order.order_pk, order.user_id, order.pair_id, order.quantity, order.price, order.type, order.closed", "order", "")

	var matchingOrders []map[string]string
	for _, ord := range allOrders {
		if ord["order.pair_id"] == fmt.Sprintf("%d", req.PairID) &&
			ord["order.type"] == reverseType &&
			ord["order.closed"] == "" {
			matchingOrders = append(matchingOrders, ord)
		}
	}

	if req.Type == "buy" {
		sort.Slice(matchingOrders, func(i, j int) bool {
			priceI, _ := strconv.ParseFloat(matchingOrders[i]["order.price"], 64)
			priceJ, _ := strconv.ParseFloat(matchingOrders[j]["order.price"], 64)
			return priceI < priceJ
		})
	} else {
		sort.Slice(matchingOrders, func(i, j int) bool {
			priceI, _ := strconv.ParseFloat(matchingOrders[i]["order.price"], 64)
			priceJ, _ := strconv.ParseFloat(matchingOrders[j]["order.price"], 64)
			return priceI > priceJ
		})
	}

	remainingQty := req.Quantity

	for _, matchOrder := range matchingOrders {
		if remainingQty <= 0 {
			break
		}

		matchPrice, _ := strconv.ParseFloat(matchOrder["order.price"], 64)
		matchQty, _ := strconv.ParseFloat(matchOrder["order.quantity"], 64)
		matchUserID := matchOrder["order.user_id"]
		matchOrderPK := matchOrder["order.order_pk"]

		var canMatch bool
		if req.Type == "buy" {
			canMatch = matchPrice <= req.Price
		} else {
			canMatch = matchPrice >= req.Price
		}

		if !canMatch {
			continue
		}

		execQty := matchQty
		if remainingQty < matchQty {
			execQty = remainingQty
		}

		var execPrice float64
		if req.Type == "sell" {
			execPrice = req.Price
		} else {
			execPrice = matchPrice
		}

		closedTime := strconv.FormatInt(time.Now().Unix(), 10)

		if req.Type == "buy" {
			h.updateBalance(userID, firstLotID, execQty)
			h.updateBalance(matchUserID, secondLotID, execQty*execPrice)
			refund := execQty * (req.Price - execPrice)
			if refund > 0 {
				h.updateBalance(userID, secondLotID, refund)
			}
		} else {
			h.updateBalance(userID, secondLotID, execQty*execPrice)
			h.updateBalance(matchUserID, firstLotID, execQty)
			refundBuyer := execQty * (matchPrice - execPrice)
			if refundBuyer > 0 {
				h.updateBalance(matchUserID, secondLotID, refundBuyer)
			}
		}

		h.db.Delete("order", fmt.Sprintf("order.order_pk = %s", matchOrderPK))

		leftoverQty := matchQty - execQty
		if leftoverQty > 0 {
			h.db.Insert("order", fmt.Sprintf("%s, %d, %f, %f, %s, ", matchUserID, req.PairID, leftoverQty, matchPrice, reverseType))
		}

		h.db.Insert("order", fmt.Sprintf("%s, %d, %f, %f, %s, %s", matchUserID, req.PairID, execQty, execPrice, reverseType, closedTime))
		h.db.Insert("order", fmt.Sprintf("%s, %d, %f, %f, %s, %s", userID, req.PairID, execQty, execPrice, req.Type, closedTime))

		remainingQty -= execQty
	}

	var orderID int
	if remainingQty > 0 {
		h.db.Insert("order", fmt.Sprintf("%s, %d, %f, %f, %s, ", userID, req.PairID, remainingQty, req.Price, req.Type))
	}

	orders, _ := h.db.Select("order.order_pk", "order", "")
	orderID = len(orders)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(CreateOrderResponse{OrderID: orderID})
}

func (h *Handler) updateBalance(userID string, lotID string, amount float64) {
	balances, err := h.db.Select("user_lot.user_lot_pk, user_lot.quantity", "user_lot",
		fmt.Sprintf("user_lot.user_id = %s AND user_lot.lot_id = %s", userID, lotID))

	if err != nil || len(balances) == 0 {
		if amount > 0 {
			h.db.Insert("user_lot", fmt.Sprintf("%s, %s, %f", userID, lotID, amount))
		}
		return
	}

	currentQty, _ := strconv.ParseFloat(balances[0]["user_lot.quantity"], 64)
	newQty := currentQty + amount
	balancePK := balances[0]["user_lot.user_lot_pk"]

	h.db.Delete("user_lot", fmt.Sprintf("user_lot.user_lot_pk = %s", balancePK))
	h.db.Insert("user_lot", fmt.Sprintf("%s, %s, %f", userID, lotID, newQty))
}

func (h *Handler) GetOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	rows, err := h.db.Select("order.order_pk, order.user_id, order.pair_id, order.quantity, order.price, order.type, order.closed", "order", "")
	if err != nil {
		http.Error(w, "ошибка получения ордеров", http.StatusInternalServerError)
		return
	}

	var orders []OrderResponse
	for _, row := range rows {
		orderID, _ := strconv.Atoi(row["order.order_pk"])
		userID, _ := strconv.Atoi(row["order.user_id"])
		pairID, _ := strconv.Atoi(row["order.pair_id"])
		qty, _ := strconv.ParseFloat(row["order.quantity"], 64)
		price, _ := strconv.ParseFloat(row["order.price"], 64)

		orders = append(orders, OrderResponse{
			OrderID:  orderID,
			UserID:   userID,
			PairID:   pairID,
			Quantity: qty,
			Type:     row["order.type"],
			Price:    price,
			Closed:   row["order.closed"],
		})
	}

	if orders == nil {
		orders = []OrderResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

func (h *Handler) DeleteOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	userKey := r.Header.Get("X-USER-KEY")
	if userKey == "" {
		http.Error(w, "требуется ключ пользователя", http.StatusUnauthorized)
		return
	}

	var req DeleteOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "неверный формат запроса", http.StatusBadRequest)
		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	users, err := h.db.Select("user.user_pk", "user", fmt.Sprintf("user.key = %s", userKey))
	if err != nil || len(users) == 0 {
		http.Error(w, "пользователь не найден", http.StatusUnauthorized)
		return
	}
	userID := users[0]["user.user_pk"]

	orders, err := h.db.Select("order.order_pk, order.user_id, order.pair_id, order.quantity, order.price, order.type, order.closed", "order", fmt.Sprintf("order.order_pk = %d", req.OrderID))
	if err != nil || len(orders) == 0 {
		http.Error(w, "ордер не найден", http.StatusNotFound)
		return
	}

	order := orders[0]
	if order["order.user_id"] != userID {
		http.Error(w, "нет доступа к ордеру", http.StatusForbidden)
		return
	}

	if order["order.closed"] != "" {
		http.Error(w, "ордер уже закрыт", http.StatusBadRequest)
		return
	}

	pairID := order["order.pair_id"]
	pairs, _ := h.db.Select("pair.pair_pk, pair.first_lot_id, pair.second_lot_id", "pair", fmt.Sprintf("pair.pair_pk = %s", pairID))
	if len(pairs) > 0 {
		qty, _ := strconv.ParseFloat(order["order.quantity"], 64)
		price, _ := strconv.ParseFloat(order["order.price"], 64)

		firstLotID := pairs[0]["pair.first_lot_id"]
		secondLotID := pairs[0]["pair.second_lot_id"]

		var returnLotID string
		var returnAmount float64

		if order["order.type"] == "buy" {
			returnLotID = secondLotID
			returnAmount = qty * price
		} else {
			returnLotID = firstLotID
			returnAmount = qty
		}

		h.updateBalance(userID, returnLotID, returnAmount)
	}

	h.db.Delete("order", fmt.Sprintf("order.order_pk = %d", req.OrderID))

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "deleted"})
}

func (h *Handler) GetLots(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	rows, err := h.db.Select("lot.lot_pk, lot.name", "lot", "")
	if err != nil {
		http.Error(w, "ошибка получения лотов", http.StatusInternalServerError)
		return
	}

	var lots []LotResponse
	for _, row := range rows {
		lotID, _ := strconv.Atoi(row["lot.lot_pk"])
		lots = append(lots, LotResponse{
			LotID: lotID,
			Name:  row["lot.name"],
		})
	}

	if lots == nil {
		lots = []LotResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lots)
}

func (h *Handler) GetPairs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	rows, err := h.db.Select("pair.pair_pk, pair.first_lot_id, pair.second_lot_id", "pair", "")
	if err != nil {
		http.Error(w, "ошибка получения пар", http.StatusInternalServerError)
		return
	}

	var pairs []PairResponse
	for _, row := range rows {
		pairID, _ := strconv.Atoi(row["pair.pair_pk"])
		saleLotID, _ := strconv.Atoi(row["pair.first_lot_id"])
		buyLotID, _ := strconv.Atoi(row["pair.second_lot_id"])
		pairs = append(pairs, PairResponse{
			PairID:    pairID,
			SaleLotID: saleLotID,
			BuyLotID:  buyLotID,
		})
	}

	if pairs == nil {
		pairs = []PairResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pairs)
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	userKey := r.Header.Get("X-USER-KEY")
	if userKey == "" {
		http.Error(w, "требуется ключ пользователя", http.StatusUnauthorized)
		return
	}

	h.mutex.Lock()
	defer h.mutex.Unlock()

	users, err := h.db.Select("user.user_pk", "user", fmt.Sprintf("user.key = %s", userKey))
	if err != nil || len(users) == 0 {
		http.Error(w, "пользователь не найден", http.StatusUnauthorized)
		return
	}
	userID := users[0]["user.user_pk"]

	balances, err := h.db.Select("user_lot.user_lot_pk, user_lot.user_id, user_lot.lot_id, user_lot.quantity", "user_lot", fmt.Sprintf("user_lot.user_id = %s", userID))
	if err != nil {
		http.Error(w, "ошибка получения баланса", http.StatusInternalServerError)
		return
	}

	var result []BalanceResponse
	for _, b := range balances {
		lotID, _ := strconv.Atoi(b["user_lot.lot_id"])
		qty, _ := strconv.ParseFloat(b["user_lot.quantity"], 64)
		result = append(result, BalanceResponse{
			LotID:    lotID,
			Quantity: qty,
		})
	}

	if result == nil {
		result = []BalanceResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func (h *Handler) HandleOrder(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetOrders(w, r)
	case http.MethodPost:
		h.CreateOrder(w, r)
	case http.MethodDelete:
		h.DeleteOrder(w, r)
	default:
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
	}
}
