package main

import (
	"fmt"
	"main/src/db"
	"main/src/kafka"
	"main/src/server"
	"main/src/utils"
	"os"
)

func main() {
	store, err := db.Connect()
	if err != nil {
		fmt.Println("failed to connect to database: %w", err)
		os.Exit(1)
	}
	defer store.Close()

	newOrder := utils.Event[string]{}
	go kafka.Start(store, &newOrder)
	server.Serve(store, &newOrder)
}
