package response

import (
	"encoding/json"
	"net/http"
)

type ErrorDetails struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error ErrorDetails `json:"error"`
}

func JSON(w http.ResponseWriter, status int, data any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(data)
}

func Error(w http.ResponseWriter, status int, code string, message string) error {
	return JSON(
		w,
		status,
		ErrorResponse{
			Error: ErrorDetails{
				Code:    code,
				Message: message,
			},
		},
	)
}
