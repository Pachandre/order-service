package main

import (
	"fmt"
	"main/src/db"
	"main/src/kafka"
	"main/src/server"
	"main/src/utils"
	"os"
)

func createTestRow(store *db.Store) {
	store.InsertOrder(db.Order{
		OrderUid:          "b563feb7b2b84b6test",
		TrackNumber:       "WBILMTESTTRACK",
		Entry:             "WBIL",
		Locale:            "en",
		InternalSignature: "",
		CustomerId:        "test",
		DeliveryService:   "meest",
		Shardkey:          "9",
		SmId:              99,
		DateCreated:       "2021-11-26T06:22:19Z",
		OofShard:          "1",
		Delivery: db.Delivery{
			Name:    "Test Testov",
			Phone:   "+9720000000",
			Zip:     "2639809",
			City:    "Kiryat Mozkin",
			Address: "Ploshad Mira 15",
			Region:  "Kraiot",
			Email:   "test@gmail.com",
		},
		Payment: db.Payment{
			Transaction:  "b563feb7b2b84b6test",
			RequestId:    "",
			Currency:     "USD",
			Provider:     "wbpay",
			Amount:       1817,
			PaymentDt:    1637907727,
			Bank:         "alpha",
			DeliveryCost: 1500,
			GoodsTotal:   317,
			CustomFee:    0,
		},
		Items: []db.Item{
			{
				ChrtId:      9934930,
				TrackNumber: "WBILMTESTTRACK",
				Price:       453,
				Rid:         "ab4219087a764ae0btest",
				Name:        "Mascaras",
				Sale:        30,
				Size:        "0",
				TotalPrice:  317,
				Nm_id:       2389212,
				Brand:       "Vivienne Sabo",
				Status:      202,
			},
		},
	})
}

func main() {
	store, err := db.Connect()
	if err != nil {
		fmt.Println("failed to connect to database: %w", err)
		os.Exit(1)
	}
	defer store.Close()
	store.Clear()

	newOrder := utils.Event[string]{}
	go kafka.Start(&store, &newOrder)
	server.Serve(&store, &newOrder)
}
