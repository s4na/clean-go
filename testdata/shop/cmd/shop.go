package cmd

import (
	"database/sql"
	"net/http"

	"example.com/shop/internal/handler"
	"example.com/shop/internal/infra"
	"example.com/shop/internal/usecase"
)

func NewHandler(db *sql.DB) http.Handler {
	catalog := usecase.Catalog{Inventory: infra.Inventory{DB: db}}
	mux := http.NewServeMux()
	mux.Handle("HEAD /stock/{sku}", handler.Stock{Catalog: catalog})
	return mux
}
