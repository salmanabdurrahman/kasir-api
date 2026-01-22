package seeders

import (
	"fmt"
	"kasir-api/internal/models"

	"gorm.io/gorm"
)

// Function to load seed data into the database
func LoadSeeds(db *gorm.DB) {
	var count int64

	// Category Seeds
	db.Model(&models.Category{}).Count(&count)

	if count > 0 {
		fmt.Println("[Seeder] Categories already seeded, skipping...")
		return
	}

	cFood := models.Category{Name: "Makanan", Description: "Makanan ringan dan berat"}
	cDrink := models.Category{Name: "Minuman", Description: "Minuman segar dan serbuk"}
	cHygiene := models.Category{Name: "Kebersihan", Description: "Sabun, sampo, dan deterjen"}
	cStaple := models.Category{Name: "Sembako", Description: "Kebutuhan pokok sehari-hari"}

	categories := []*models.Category{&cFood, &cDrink, &cHygiene, &cStaple}
	result := db.Create(&categories)
	if result.Error != nil {
		fmt.Println("[Seeder] Failed to seed categories:", result.Error)
		return
	}
	fmt.Println("[Seeder] Categories seeded successfully!")

	// Product Seeds
	db.Model(&models.Product{}).Count(&count)

	if count > 0 {
		fmt.Println("[Seeder] Products already seeded, skipping...")
		return
	}

	products := []models.Product{
		{Name: "Indomie Goreng Original", Price: 3500, Stock: 100, CategoryID: cFood.ID},
		{Name: "Chitato Sapi Panggang", Price: 12000, Stock: 30, CategoryID: cFood.ID},
		{Name: "Roti Tawar Sari Roti", Price: 15000, Stock: 10, CategoryID: cFood.ID},
		{Name: "Kopi Kapal Api (Sachet)", Price: 1500, Stock: 200, CategoryID: cDrink.ID},
		{Name: "Teh Pucuk Harum 350ml", Price: 4000, Stock: 50, CategoryID: cDrink.ID},
		{Name: "Minyak Goreng Bimoli 1L", Price: 22000, Stock: 20, CategoryID: cStaple.ID},
		{Name: "Beras Rojolele 5kg", Price: 75000, Stock: 15, CategoryID: cStaple.ID},
		{Name: "Telur Ayam (1kg)", Price: 28000, Stock: 25, CategoryID: cStaple.ID},
		{Name: "Sabun Lifebuoy Cair", Price: 25000, Stock: 40, CategoryID: cHygiene.ID},
		{Name: "Shampoo Clear Menthol", Price: 32000, Stock: 35, CategoryID: cHygiene.ID},
	}

	result = db.Create(&products)
	if result.Error != nil {
		fmt.Println("[Seeder] Failed to seed products:", result.Error)
		return
	}

	fmt.Println("[Seeder] Products seeded successfully!")
}
