package routes

import (
	"basic_test_server/handlers"
	"net/http"
)

func RegisterProductRoutes(mux *http.ServeMux, h *handlers.ProductHandler) {
	mux.HandleFunc("GET /products", h.List)
	mux.HandleFunc("GET /products/{id}", h.GetByID)
	mux.HandleFunc("POST /products", h.Create)
	mux.HandleFunc("PUT /products/{id}", h.Update)
	mux.HandleFunc("DELETE /products/{id}", h.Delete)
}
