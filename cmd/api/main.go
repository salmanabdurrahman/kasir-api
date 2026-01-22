package main

import (
	"fmt"
	"kasir-api/internal/config"
	"kasir-api/internal/handlers"
	"kasir-api/internal/models"
	"kasir-api/internal/seeders"
	"kasir-api/internal/utils/response"
	"net/http"
)

func main() {
	// Initialize database connection
	config.ConnectDatabase()

	// Migrate the database schema
	config.DB.AutoMigrate(&models.Product{})
	fmt.Println("Database migrated successfully!")

	// Load seed data
	seeders.LoadSeeds(config.DB)

	// Define HTTP routes and handlers
	http.HandleFunc("/api/products", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetAllProducts(w, r)
		case http.MethodPost:
			handlers.CreateProduct(w, r)
		default:
			response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	http.HandleFunc("/api/products/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handlers.GetProductByID(w, r)
		case http.MethodPut:
			handlers.UpdateProduct(w, r)
		case http.MethodDelete:
			handlers.DeleteProduct(w, r)
		default:
			response.Error(w, http.StatusMethodNotAllowed, "Method not allowed")
		}
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, http.StatusOK, "Server Running with Postgres", nil)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response.Success(w, http.StatusOK, "Welcome to Kasir API", map[string]any{
			"version":   "1.0",
			"endpoints": []string{"/api/products", "/health"},
		})
	})

	// Start the HTTP server
	fmt.Println("Server is running on port 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Failed to start server:", err)
	}
}
