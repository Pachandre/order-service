package server

import (
	"fmt"
	"main/src/db"
	"main/src/utils"
	"net/http"

	"github.com/gorilla/websocket"
)

type webSocketHandler struct {
	newOrder *utils.Event[string]
	store    *db.Store
	upgrader websocket.Upgrader
}

func (wsh *webSocketHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	connection, err := wsh.upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Printf("WebSocket | error upgrading connection to websocket: %s\n", err)
		return
	}
	defer connection.Close()

	connection.WriteJSON(struct {
		Type  string
		Value []string
	}{
		Type:  "ids",
		Value: wsh.store.Orders(),
	})
	unsubscribe := wsh.newOrder.Subscribe(func(value string) {
		connection.WriteJSON(struct {
			Type  string
			Value string
		}{
			Type:  "newid",
			Value: value,
		})
	})
	defer unsubscribe()

	for {
		_, _, err := connection.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				fmt.Printf("WebSocket | error reading message: %s\n", err)
			}
			break
		}
	}
}

func NewWebSocketHandler(store *db.Store, newOrder *utils.Event[string]) *webSocketHandler {
	return &webSocketHandler{
		upgrader: websocket.Upgrader{},
		store:    store,
		newOrder: newOrder,
	}
}
