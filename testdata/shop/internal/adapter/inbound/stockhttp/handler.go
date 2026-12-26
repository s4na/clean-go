package stockhttp

import (
	"net/http"

	"example.com/shop/internal/usecase/availability"
)

type Handler struct {
	Catalog availability.Catalog
}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	available, err := h.Catalog.Available(r.Context(), r.PathValue("sku"))
	switch {
	case err != nil:
		w.WriteHeader(http.StatusInternalServerError)
	case !available:
		w.WriteHeader(http.StatusNotFound)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
