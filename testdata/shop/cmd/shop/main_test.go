package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/shop/internal/adapter/outbound/stockmem"
	"example.com/shop/internal/adapter/outbound/stocksql"
	"example.com/shop/internal/usecase/availability"
)

var _ availability.Inventory = stocksql.Inventory{}

type unavailableInventory struct{}

func (unavailableInventory) Quantity(context.Context, string) (int, error) {
	return 0, errors.New("inventory unavailable")
}

func TestStock(t *testing.T) {
	inventory := stockmem.New(map[string]int{"tea": 3, "coffee": 0})
	for _, tc := range []struct {
		sku       string
		inventory availability.Inventory
		want      int
	}{
		{sku: "tea", inventory: inventory, want: http.StatusNoContent},
		{sku: "coffee", inventory: inventory, want: http.StatusNotFound},
		{sku: "unknown", inventory: inventory, want: http.StatusNotFound},
		{sku: "tea", inventory: unavailableInventory{}, want: http.StatusInternalServerError},
	} {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodHead, "/stock/"+tc.sku, nil)
		response := httptest.NewRecorder()
		newHandler(tc.inventory).ServeHTTP(response, request)
		if response.Code != tc.want {
			t.Errorf("HEAD %s with %T returned %d, want %d", request.URL.Path, tc.inventory, response.Code, tc.want)
		}
	}
}
