package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"main/src/kafka"
	"math/rand"
	"time"

	kgo "github.com/segmentio/kafka-go"
)

var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

func randString(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func randomOrder() map[string]any {
	order := map[string]any{
		"order_uid":          randString(16),
		"track_number":       randString(12),
		"entry":              "WBIL",
		"locale":             "en",
		"internal_signature": "",
		"customer_id":        randString(6),
		"delivery_service":   "meest",
		"shardkey":           fmt.Sprint(rand.Intn(10)),
		"sm_id":              rand.Intn(100),
		"date_created":       time.Now().UTC().Format(time.RFC3339),
		"oof_shard":          fmt.Sprint(rand.Intn(5)),

		"delivery": map[string]any{
			"name":    "John Doe",
			"phone":   "+123456789",
			"zip":     "123456",
			"city":    "Metropolis",
			"address": "Main St 42",
			"region":  "Central",
			"email":   "test@example.com",
		},

		"payment": map[string]any{
			"transaction":   randString(16),
			"request_id":    "",
			"currency":      "USD",
			"provider":      "wbpay",
			"amount":        rand.Intn(2000) + 100,
			"payment_dt":    time.Now().Unix(),
			"bank":          "alpha",
			"delivery_cost": 500,
			"goods_total":   300,
			"custom_fee":    0,
		},

		"items": []map[string]any{
			{
				"chrt_id":      rand.Intn(9999999),
				"track_number": randString(12),
				"price":        rand.Intn(500) + 100,
				"rid":          randString(12),
				"name":         "Item " + randString(4),
				"sale":         rand.Intn(50),
				"size":         "M",
				"total_price":  rand.Intn(500),
				"nm_id":        rand.Intn(999999),
				"brand":        "BrandX",
				"status":       200,
			},
		},
	}

	switch rand.Intn(15) {
	case 0:
		delete(order, "customer_id")
	case 1:
		order["sm_id"] = "not-a-number"
	case 2:
		order["hacker_field"] = "oops"
	case 3:
		order["payment"].(map[string]any)["amount"] = "string-instead-of-int"
	}

	return order
}

func RunFaker() {
	writer := &kgo.Writer{
		Addr:     kgo.TCP(kafka.GetBrokers()[0]),
		Topic:    "orders",
		Balancer: &kgo.LeastBytes{},
	}

	defer writer.Close()

	for {
		order := randomOrder()
		data, _ := json.Marshal(order)

		msg := kgo.Message{
			Key:   []byte(order["order_uid"].(string)),
			Value: data,
		}

		s, _ := json.MarshalIndent(order, "", "\t")
		fmt.Printf("Producing: \n%s\n", s)

		err := writer.WriteMessages(context.Background(), msg)
		if err != nil {
			log.Println("failed to write message:", err)
		}

		time.Sleep(time.Second * time.Duration(rand.Intn(10)+2))
	}
}

// func main() {
// 	RunFaker()
// }
