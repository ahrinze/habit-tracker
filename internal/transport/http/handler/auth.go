package handler

import (
	"encoding/json"
	"net/http"

	"github.com/ahrinze/habit-tracker/internal/domain/auth"
)

type AuthHandler struct {
	service *auth.AuthService
}

func NewAuthHandler(service *auth.AuthService) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	// Deserialize the request
	var req LoginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(300)

		// return json.NewEncoder(w).Encode({"error", "mi"})
	}

	// Call the login service
	response, err := h.service.Login(
		r.Context(),
		&auth.LoginRequest{
			Username: req.Username,
			Password: req.Password,
		})
	if err != nil {
		return
	}

	// return a response
	w.Header().Set(
		"Content-Type",
		"application/json",
	)
	w.WriteHeader(http.StatusOK)
	
	json.NewEncoder(w).Encode(&response)
}
