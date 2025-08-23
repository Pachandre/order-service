package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"main/src/db"
	"main/src/env"
	"main/src/utils"
	"strings"

	"github.com/segmentio/kafka-go"
)

func GetBrokers() []string {
	raw := env.GetOrPanic("KAFKA_BROKERS")
	return strings.Split(raw, ",")
}

func Start(store *db.Store, newOrder *utils.Event[string]) {
	brokers := GetBrokers()
	topic := env.GetOrPanic("KAFKA_TOPIC")
	groupID := env.GetOrPanic("KAFKA_GROUP_ID")

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     brokers,
		Topic:       topic,
		GroupID:     groupID,
		StartOffset: kafka.FirstOffset,
	})
	defer reader.Close()

	ctx := context.Background()
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			fmt.Printf("Kafka | failed to read message: \n\t%v\n", err)
			continue
		}

		var order db.Order
		if err := json.Unmarshal(msg.Value, &order); err != nil {
			fmt.Printf("Kafka | failed to parse message to Order: \n\t%v, raw=%s\n", err, string(msg.Value))
			if err := reader.CommitMessages(ctx, msg); err != nil {
				fmt.Printf("Kafka | failed to commit bad message: \n\t%v\n", err)
			}
			continue
		}
		if err := store.InsertOrder(order); err != nil {
			fmt.Printf("Kafka | failed to insert order into database: \n\t%v\n", err)
			s, _ := json.MarshalIndent(order, "", "\t")
			fmt.Printf("Kakfa | parsed order: \n\t%s\n", s)
			continue
		}
		if err := reader.CommitMessages(ctx, msg); err != nil {
			fmt.Printf("Kafka | failed to commit message: \n\t%v\n", err)
		}
		newOrder.Invoke(order.OrderUid)
	}
}
