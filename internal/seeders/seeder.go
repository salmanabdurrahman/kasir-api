package seeders

import (
	"fmt"
	"kasir-api/internal/models"

	"gorm.io/gorm"
)

// Function to load seed data into the database
func LoadSeeds(db *gorm.DB) {
	var count int64
	db.Model(&models.Product{}).Count(&count)

	if count > 0 {
		fmt.Println("[Seeder] Products already seeded, skipping...")
		return
	}

	products := []models.Product{
		{Name: "Indomie Goreng Original", Price: 3500, Stock: 100},
		{Name: "Kopi Kapal Api (Sachet)", Price: 1500, Stock: 200},
		{Name: "Teh Pucuk Harum 350ml", Price: 4000, Stock: 50},
		{Name: "Chitato Sapi Panggang", Price: 12000, Stock: 30},
		{Name: "Minyak Goreng Bimoli 1L", Price: 22000, Stock: 20},
		{Name: "Beras Rojolele 5kg", Price: 75000, Stock: 15},
		{Name: "Telur Ayam (1kg)", Price: 28000, Stock: 25},
		{Name: "Sabun Lifebuoy Cair", Price: 25000, Stock: 40},
		{Name: "Shampoo Clear Menthol", Price: 32000, Stock: 35},
		{Name: "Roti Tawar Sari Roti", Price: 15000, Stock: 10},
	}

	result := db.Create(&products)
	if result.Error != nil {
		fmt.Println("[Seeder] Failed to seed products:", result.Error)
		return
	}

	fmt.Println("[Seeder] Products seeded successfully!")
}
