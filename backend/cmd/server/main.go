package main

import (
	"log"
	"net/http"
	"restaurante/internal/api"
	"restaurante/internal/database"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	database.InitDB("restaurant.db")
	database.CreateTables()

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Register API Routes
	api.RegisterRoutes(r)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Restaurante API is running"))
	})

	log.Println("Server starting on :8080")
	http.ListenAndServe(":8080", r)
}
