package main

import (
	"fmt"
	"kasir-api/internal/config"
	"kasir-api/internal/models"
	"kasir-api/internal/routes"
	"kasir-api/internal/seeders"
	"net/http"
)

func main() {
	// Initialize database connection
	config.ConnectDatabase()

	// Migrate the database schema
	config.DB.AutoMigrate(&models.Product{}, &models.Category{}, &models.Transaction{}, &models.TransactionDetail{})
	fmt.Println("Database migrated successfully!")

	// Load seed data
	seeders.LoadSeeds(config.DB)

	// Initialize API routes
	routes.InitAPIRoutes()

	// Start the HTTP server
	fmt.Println("Server is running on port 8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Failed to start server:", err)
	}
}
