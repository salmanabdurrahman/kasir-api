package handlers

import (
	"kasir-api/internal/config"
	"kasir-api/internal/models"
	"kasir-api/internal/utils/response"
	"net/http"
	"time"
)

// Function to get today's report
func GetTodayReport(w http.ResponseWriter, r *http.Request) {
	// Get today's start and end timestamps
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 999999999, now.Location())

	startTimestamp := startOfDay.Unix()
	endTimestamp := endOfDay.Unix()

	report := generateReport(startTimestamp, endTimestamp)
	response.Success(w, http.StatusOK, "Today's report retrieved successfully", report)
}

// Function to get report by date range
func GetReportByDateRange(w http.ResponseWriter, r *http.Request) {
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")

	// Validate parameters
	if startDateStr == "" || endDateStr == "" {
		response.Error(w, http.StatusBadRequest, "start_date and end_date are required")
		return
	}

	// Parse dates (format: 2006-01-02)
	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid start_date format. Use YYYY-MM-DD")
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid end_date format. Use YYYY-MM-DD")
		return
	}

	// Set time to start and end of day
	startOfDay := time.Date(startDate.Year(), startDate.Month(), startDate.Day(), 0, 0, 0, 0, startDate.Location())
	endOfDay := time.Date(endDate.Year(), endDate.Month(), endDate.Day(), 23, 59, 59, 999999999, endDate.Location())

	startTimestamp := startOfDay.Unix()
	endTimestamp := endOfDay.Unix()

	report := generateReport(startTimestamp, endTimestamp)
	response.Success(w, http.StatusOK, "Report retrieved successfully", report)
}

// Helper function to generate report
func generateReport(startTimestamp, endTimestamp int64) map[string]any {
	// Get total revenue and total transactions
	var totalRevenue float64
	var totalTransactions int64

	config.DB.Model(&models.Transaction{}).
		Where("created_at BETWEEN ? AND ?", startTimestamp, endTimestamp).
		Select("COALESCE(SUM(total_amount), 0) as total_revenue, COUNT(*) as total_transactions").
		Row().Scan(&totalRevenue, &totalTransactions)

	// Get best selling product
	type ProductSales struct {
		ProductID   uint
		ProductName string
		TotalQty    int
	}

	var productSales ProductSales
	config.DB.Table("transaction_details").
		Select("transaction_details.product_id, products.name as product_name, SUM(transaction_details.quantity) as total_qty").
		Joins("JOIN products ON products.id = transaction_details.product_id").
		Joins("JOIN transactions ON transactions.id = transaction_details.transaction_id").
		Where("transactions.created_at BETWEEN ? AND ?", startTimestamp, endTimestamp).
		Group("transaction_details.product_id, products.name").
		Order("total_qty DESC").
		Limit(1).
		Scan(&productSales)

	// Prepare response
	report := map[string]any{
		"total_revenue":        totalRevenue,
		"total_transactions":   totalTransactions,
		"best_selling_product": nil,
	}

	// Only include best selling product if there are transactions
	if productSales.ProductName != "" {
		report["best_selling_product"] = map[string]any{
			"name":     productSales.ProductName,
			"qty_sold": productSales.TotalQty,
		}
	}

	return report
}
