package routes

import (
	"basic_test_server/handlers"
	"net/http"
)

func RegisterUserRoutes(mux *http.ServeMux, h *handlers.UserHandler) {
	mux.HandleFunc("GET /users", h.List)
	mux.HandleFunc("GET /users/{id}", h.GetByID)
	mux.HandleFunc("POST /users", h.Create)
	mux.HandleFunc("PUT /users/{id}", h.Update)
	mux.HandleFunc("DELETE /users/{id}", h.Delete)
}
