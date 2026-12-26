package handler

import (
	"net/http"

	"example.com/shop/internal/usecase"
)

type Stock struct {
	Catalog usecase.Catalog
}

func (s Stock) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	available, err := s.Catalog.Available(r.Context(), r.PathValue("sku"))
	switch {
	case err != nil:
		w.WriteHeader(http.StatusInternalServerError)
	case !available:
		w.WriteHeader(http.StatusNotFound)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
