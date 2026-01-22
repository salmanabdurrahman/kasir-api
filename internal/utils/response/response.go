package response

import (
	"encoding/json"
	"net/http"
)

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Function to send JSON response
func JSON(w http.ResponseWriter, statusCode int, status string, message string, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := Response{
		Status:  status,
		Message: message,
		Data:    data,
	}

	json.NewEncoder(w).Encode(response)
}

// Function to send success response
func Success(w http.ResponseWriter, statusCode int, message string, data any) {
	JSON(w, statusCode, "success", message, data)
}

// Function to send error response
func Error(w http.ResponseWriter, statusCode int, message string) {
	JSON(w, statusCode, "error", message, nil)
}
