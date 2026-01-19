package main

type Config struct {
	Lots         []string `json:"lots"`
	DatabaseIP   string   `json:"database_ip"`
	DatabasePort int      `json:"database_port"`
}

type CreateUserRequest struct {
	Username string `json:"username"`
}

type CreateUserResponse struct {
	Key string `json:"key"`
}

type CreateOrderRequest struct {
	PairID   int     `json:"pair_id"`
	Quantity float64 `json:"quantity"`
	Price    float64 `json:"price"`
	Type     string  `json:"type"`
}

type CreateOrderResponse struct {
	OrderID int `json:"order_id"`
}

type DeleteOrderRequest struct {
	OrderID int `json:"order_id"`
}

type OrderResponse struct {
	OrderID  int     `json:"order_id"`
	UserID   int     `json:"user_id"`
	PairID   int     `json:"pair_id"`
	Quantity float64 `json:"quantity"`
	Type     string  `json:"type"`
	Price    float64 `json:"price"`
	Closed   string  `json:"closed"`
}

type LotResponse struct {
	LotID int    `json:"lot_id"`
	Name  string `json:"name"`
}

type PairResponse struct {
	PairID    int `json:"pair_id"`
	SaleLotID int `json:"sale_lot_id"`
	BuyLotID  int `json:"buy_lot_id"`
}

type BalanceResponse struct {
	LotID    int     `json:"lot_id"`
	Quantity float64 `json:"quantity"`
}
