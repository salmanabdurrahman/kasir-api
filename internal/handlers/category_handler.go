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

// Function to get all categories
func GetAllCategories(w http.ResponseWriter, r *http.Request) {
	var categories []models.Category

	result := config.DB.Find(&categories)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve categories")
		return
	}

	response.Success(w, http.StatusOK, "Categories retrieved successfully", categories)
}

// Function to get a category by ID
func GetCategoryByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/categories/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var category models.Category
	result := config.DB.First(&category, id)
	if result.Error != nil {
		response.Error(w, http.StatusNotFound, "Category not found")
		return
	}

	response.Success(w, http.StatusOK, "Category retrieved successfully", category)
}

// Function to create a new category
func CreateCategory(w http.ResponseWriter, r *http.Request) {
	var category models.Category

	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	result := config.DB.Create(&category)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to create category")
		return
	}

	response.Success(w, http.StatusCreated, "Category created successfully", category)
}

// Function to update a category
func UpdateCategory(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/categories/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var category models.Category
	result := config.DB.First(&category, id)
	if result.Error != nil {
		response.Error(w, http.StatusNotFound, "Category not found")
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&category); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	result = config.DB.Save(&category)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to update category")
		return
	}

	response.Success(w, http.StatusOK, "Category updated successfully", category)
}

// Function to delete a category
func DeleteCategory(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/categories/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid category ID")
		return
	}

	var category models.Category
	result := config.DB.Delete(&category, id)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to delete category")
		return
	}

	if result.RowsAffected == 0 {
		response.Error(w, http.StatusNotFound, "Category not found")
		return
	}

	response.Success(w, http.StatusOK, "Category deleted successfully", nil)
}
