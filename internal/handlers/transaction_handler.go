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

// Function to get all transactions
func GetAllTransactions(w http.ResponseWriter, r *http.Request) {
	var transactions []models.Transaction

	result := config.DB.Find(&transactions)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve transactions")
		return
	}

	response.Success(w, http.StatusOK, "Transactions retrieved successfully", transactions)
}

// Function to get a transaction by ID
func GetTransactionByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/transactions/")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid transaction ID")
		return
	}

	var transaction models.Transaction
	result := config.DB.First(&transaction, id)
	if result.Error != nil {
		response.Error(w, http.StatusNotFound, "Transaction not found")
		return
	}

	// Get transaction details with product information
	var details []models.TransactionDetail
	result = config.DB.Preload("Product.Category").Where("transaction_id = ?", transaction.ID).Find(&details)
	if result.Error != nil {
		response.Error(w, http.StatusInternalServerError, "Failed to retrieve transaction details")
		return
	}

	responseData := map[string]any{
		"transaction": transaction,
		"details":     details,
	}

	response.Success(w, http.StatusOK, "Transaction retrieved successfully", responseData)
}

// Function to create a new transaction (checkout)
func CreateTransaction(w http.ResponseWriter, r *http.Request) {
	var checkoutRequest models.CheckoutRequest

	if err := json.NewDecoder(r.Body).Decode(&checkoutRequest); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Validate items
	if len(checkoutRequest.Items) == 0 {
		response.Error(w, http.StatusBadRequest, "Items cannot be empty")
		return
	}

	// Begin transaction
	tx := config.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	var totalAmount float64
	var transactionDetails []models.TransactionDetail

	// Process each item
	for _, item := range checkoutRequest.Items {
		// Validate quantity
		if item.Quantity <= 0 {
			tx.Rollback()
			response.Error(w, http.StatusBadRequest, "Quantity must be greater than 0")
			return
		}

		// Get product
		var product models.Product
		if err := tx.First(&product, item.ProductID).Error; err != nil {
			tx.Rollback()
			response.Error(w, http.StatusNotFound, "Product not found")
			return
		}

		// Check stock
		if product.Stock < item.Quantity {
			tx.Rollback()
			response.Error(w, http.StatusBadRequest, "Insufficient stock for product: "+product.Name)
			return
		}

		// Calculate total price for this item
		itemTotal := product.Price * float64(item.Quantity)
		totalAmount += itemTotal

		// Update product stock
		product.Stock -= item.Quantity
		if err := tx.Save(&product).Error; err != nil {
			tx.Rollback()
			response.Error(w, http.StatusInternalServerError, "Failed to update product stock")
			return
		}

		// Prepare transaction detail
		transactionDetails = append(transactionDetails, models.TransactionDetail{
			ProductID:  product.ID,
			Quantity:   item.Quantity,
			TotalPrice: itemTotal,
		})
	}

	// Create transaction
	transaction := models.Transaction{
		TotalAmount: totalAmount,
	}

	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "Failed to create transaction")
		return
	}

	// Create transaction details
	for i := range transactionDetails {
		transactionDetails[i].TransactionID = transaction.ID
	}

	// Batch insert transaction details
	if err := tx.Create(&transactionDetails).Error; err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "Failed to create transaction details")
		return
	}

	// Commit transaction
	if err := tx.Commit().Error; err != nil {
		tx.Rollback()
		response.Error(w, http.StatusInternalServerError, "Failed to commit transaction")
		return
	}

	// Reload transaction details with product information for response
	var responseDetails []models.TransactionDetail
	config.DB.Preload("Product.Category").Where("transaction_id = ?", transaction.ID).Find(&responseDetails)

	// Prepare response with details
	responseData := map[string]any{
		"transaction": transaction,
		"details":     responseDetails,
	}

	response.Success(w, http.StatusCreated, "Transaction created successfully", responseData)
}
