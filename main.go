package main

import (
	"log"
	"net/http"

	"checkout-api/handlers"
	"checkout-api/store"
)

func main() {
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)

	log.Fatal(http.ListenAndServe(":8080", handler.Routes()))
}
