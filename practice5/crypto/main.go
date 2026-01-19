package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

func main() {
	configFile, err := os.ReadFile("config.json")
	if err != nil {
		fmt.Println("Ошибка чтения config.json:", err)
		return
	}
	var config Config
	if err := json.Unmarshal(configFile, &config); err != nil {
		fmt.Println("Ошибка парсинга config.json:", err)
		return
	}

	db := NewDBClient(config.DatabaseIP, config.DatabasePort)
	fmt.Println("Ожидание подключения к базе данных...")
	for i := 0; i < 10; i++ {
		_, err := db.Select("lot.lot_pk, lot.name", "lot", "")
		if err == nil {
			break
		}
		time.Sleep(time.Second)
	}
	handler := NewHandler(db, &config)
	if !handler.CheckLotsExist() {
		fmt.Println("Инициализация лотов...")
		if err := handler.InitializeLots(); err != nil {
			fmt.Println("Ошибка инициализации лотов:", err)
		}
	}
	if !handler.CheckPairsExist() {
		fmt.Println("Инициализация пар...")
		if err := handler.InitializePairs(); err != nil {
			fmt.Println("Ошибка инициализации пар:", err)
		}
	}
	http.HandleFunc("/user", handler.CreateUser)
	http.HandleFunc("/order", handler.HandleOrder)
	http.HandleFunc("/lot", handler.GetLots)
	http.HandleFunc("/pair", handler.GetPairs)
	http.HandleFunc("/balance", handler.GetBalance)
	fmt.Println("Биржа запущена на порту 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Ошибка запуска сервера:", err)
	}
}
