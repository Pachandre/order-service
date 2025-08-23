package server

import (
	"encoding/json"
	"fmt"
	"main/src/db"
	"main/src/env"
	"main/src/utils"
	"net/http"

	"github.com/gorilla/mux"
)

func index(w http.ResponseWriter, req *http.Request) {
	http.ServeFile(w, req, "src/server/public/index.html")
}

func ws(store *db.Store, newOrder *utils.Event[string]) http.Handler {
	return NewWebSocketHandler(store, newOrder)
}

func order(store *db.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		vars := mux.Vars(req)
		orderID := vars["id"]

		res, err := store.Order(orderID)
		encoder := json.NewEncoder(w)
		if err != nil {
			fmt.Printf("%v\n", err)
			err = encoder.Encode(struct {
				Ok bool
			}{
				Ok: false,
			})
			if err != nil {
				fmt.Printf("error while sending data to frontend: %v\n", err)
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
		err = encoder.Encode(struct {
			Ok    bool
			Value db.Order
		}{
			Ok:    true,
			Value: res,
		})
		if err != nil {
			fmt.Printf("error while sending data to frontend: %v\n", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

func Serve(store *db.Store, newOrder *utils.Event[string]) {
	router := mux.NewRouter()
	router.PathPrefix("/public/").Handler(http.StripPrefix("/public/", http.FileServer(http.Dir("src/server/public"))))

	router.Handle("/ws", ws(store, newOrder))
	router.HandleFunc("/order/{id}", order(store))
	router.HandleFunc("/{id}", index)
	router.HandleFunc("/", index)

	addr := env.GetOrPanic("SITE_ADDR")
	fmt.Printf("Server starting on http://%s\n", addr)
	http.ListenAndServe(addr, router)
}
