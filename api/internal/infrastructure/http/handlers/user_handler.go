package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"auth-lab/internal/application"
	"auth-lab/internal/domain"
	"auth-lab/internal/infrastructure/http/middlewares"
)

type UserHandler struct {
	userService  application.UserService
	providerType string
}

func NewUserHandler(userService application.UserService, providerType string) *UserHandler {
	return &UserHandler{
		userService:  userService,
		providerType: providerType,
	}
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	claims := middlewares.GetClaims(r.Context())

	user := &domain.User{
		ExternalID:   claims.ExternalID,
		ProviderType: h.providerType,
		Email:        claims.Email,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	if err := h.userService.CreateUser(r.Context(), user); err != nil {
		if err == domain.ErrInvalidUser {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "failed to create user: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.userService.GetUsers(r.Context())
	if err != nil {
		http.Error(w, "failed to get users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if users == nil {
		users = []*domain.User{}
	}
	json.NewEncoder(w).Encode(users)
}

func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims := middlewares.GetClaims(r.Context())

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "You are authenticated!",
		"claims":  claims,
	})
}
