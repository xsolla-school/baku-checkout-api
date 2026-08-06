package handler

import (
	"checkout-api/internal/jwt_validator"
	"encoding/json"
	"errors"
	"net/http"
	
	"checkout-api/internal/services"
)

type AuthHandler struct {
	authService *services.AuthService
}

func NewAuthHandler(authService *services.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type credentialsRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	Token string `json:"token"`
	User  struct {
		ID    int    `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	
	if err := jwt_validator.ValidateCredentials(jwt_validator.CredentialsInput{
		Email:    req.Email,
		Password: req.Password,
	}); err != nil {
		writeValidationError(w, err)
		return
	}
	
	token, user, err := h.authService.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrEmailAlreadyExists) {
			writeJSONError(w, http.StatusConflict, "email already registered")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "could not register user")
		return
	}
	
	resp := authResponse{Token: token}
	resp.User.ID = user.ID
	resp.User.Email = user.Email
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	
	if err := jwt_validator.ValidateCredentials(jwt_validator.CredentialsInput{
		Email:    req.Email,
		Password: req.Password,
	}); err != nil {
		writeValidationError(w, err)
		return
	}
	
	token, user, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			writeJSONError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		writeJSONError(w, http.StatusInternalServerError, "could not log in")
		return
	}
	
	resp := authResponse{Token: token}
	resp.User.ID = user.ID
	resp.User.Email = user.Email
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// --- shared response helpers (drop these if you already have equivalents
// in your handler package — keeping them here so this file compiles standalone) ---

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func writeValidationError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	if verrs, ok := err.(jwt_validator.Errors); ok {
		json.NewEncoder(w).Encode(map[string]any{"errors": verrs})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
}