package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/ahrinze/habit-tracker/internal/domain/auth"
	"github.com/ahrinze/habit-tracker/internal/transport/http/dto"
	"github.com/ahrinze/habit-tracker/internal/transport/http/response"
)

type AuthHandler struct {
	service *auth.AuthService
}

func NewAuthHandler(service *auth.AuthService) *AuthHandler {
	return &AuthHandler{
		service: service,
	}
}

func (h AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("received request: [%s]\n", r.URL.Path)

	// Deserialize the request
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		_ = response.Error(
			w,
			http.StatusBadRequest,
			"INVALID_JSON",
			"invalid request body",
		)
		return
	}

	// Subscribe to Login service
	res, err := h.service.Login(
		r.Context(),
		&auth.LoginRequest{
			Username: req.Username,
			Password: req.Password,
		})

	// Handle domain error
	if err != nil {
		h.handleError(w, err)
		return
	}

	// Write response to client
	_ = response.JSON(w, http.StatusOK, dto.LoginResponse{
		User: dto.User{
			ID:       res.User.ID.String(),
			Username: res.User.Username,
		},
		AccessToken:  res.AccessToken,
		RefreshToken: res.RefreshToken,
	})
}

func (h AuthHandler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrUsernameMissing):
		_ = response.Error(
			w,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			"invalid request: username is missing",
		)
	case errors.Is(err, auth.ErrPasswordMissing):
		_ = response.Error(
			w,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			"invalid request: password is missing",
		)
	case errors.Is(err, auth.ErrInvalidCredential):
		_ = response.Error(
			w,
			http.StatusUnauthorized,
			"INVALID_CREDENTIALS",
			"invalid credentials",
		)
	default:
		_ = response.Error(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"something went wrong",
		)
	}

}
