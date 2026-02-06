package handlers

import (
	"encoding/json"
	"kasir-api/internal/config"
	"kasir-api/internal/models"
	"kasir-api/internal/utils/response"
	"net/http"
	"strconv"
	"strings"
)

// Function to get all products
func GetAllProducts(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	var products []models.Product
	query := config.DB.Preload("Category")

	if name != "" {
		query = query.Where("name ILIKE ?", "%"+name+"%")
	}

	result := query.Find(&products)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve products")
		return
	}

	if result.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}

	response.Success(w, http.StatusOK, "Products retrieved successfully", products)
}

// Function to get a product by ID
func GetProductByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/products/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var product models.Product
	result := config.DB.Preload("Category").First(&product, id)
	if result.Error != nil {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}

	response.Success(w, http.StatusOK, "Product retrieved successfully", product)
}

// Function to create a new product
func CreateProduct(w http.ResponseWriter, r *http.Request) {
	var product models.Product

	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	result := config.DB.Create(&product)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create product")
		return
	}

	response.Success(w, http.StatusCreated, "Product created successfully", product)
}

// Function to update a product
func UpdateProduct(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/products/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var product models.Product
	result := config.DB.First(&product, id)
	if result.Error != nil {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&product); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	result = config.DB.Save(&product)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update product")
		return
	}

	response.Success(w, http.StatusOK, "Product updated successfully", product)
}

// Function to delete a product
func DeleteProduct(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/products/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid product ID")
		return
	}

	var product models.Product
	result := config.DB.Delete(&product, id)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete product")
		return
	}

	if result.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Product not found")
		return
	}

	response.Success(w, http.StatusOK, "Product deleted successfully", nil)
}
