package main

import (
	"log"
	"net/http"
	"time"

	"example.com/shop/internal/adapter/inbound/stockhttp"
	"example.com/shop/internal/adapter/outbound/stockmem"
	"example.com/shop/internal/usecase/availability"
)

func main() {
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           newHandler(stockmem.New(map[string]int{"tea": 3, "coffee": 0})),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}

func newHandler(inventory availability.Inventory) http.Handler {
	catalog := availability.Catalog{Inventory: inventory}
	mux := http.NewServeMux()
	mux.Handle("HEAD /stock/{sku}", stockhttp.Handler{Catalog: catalog})
	return mux
}
