package utils

import (
	"encoding/json"
	"net/http"
)

// ErrorResponse represents the standard JSON error format
type ErrorResponse struct {
	Message string `json:"message"`
	Status  string `json:"status"`
}

// SetErrorMessage sends a JSON error response
func SetErrorMessage(w http.ResponseWriter, err error, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := ErrorResponse{
		Message: err.Error(),
		Status:  "error",
	}

	json.NewEncoder(w).Encode(errorResponse)
}
