package main

import (
	"basic_test_server/handlers"
	"basic_test_server/routes"
	"basic_test_server/store"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func main() {
	userStore := store.NewUserStore()
	productStore := store.NewProductStore()

	userHandler := handlers.NewUserHandler(userStore)
	productHandler := handlers.NewProductHandler(productStore)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	routes.RegisterUserRoutes(mux, userHandler)
	routes.RegisterProductRoutes(mux, productHandler)

	log.Println("Server running on :8000")
	log.Fatal(http.ListenAndServe(":8000", loggingMiddleware(mux)))
}
