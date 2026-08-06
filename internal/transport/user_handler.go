package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"checkout-api/internal/services"
)

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.userService.SignUp(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrEmailRequired), errors.Is(err, services.ErrEmailInvalid), errors.Is(err, services.ErrPasswordRequired):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, services.ErrEmailTaken):
			http.Error(w, err.Error(), http.StatusConflict)
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.userService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrEmailRequired), errors.Is(err, services.ErrEmailInvalid), errors.Is(err, services.ErrPasswordRequired):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, services.ErrInvalidCredentials):
			http.Error(w, err.Error(), http.StatusUnauthorized)
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	signedToken, err := h.issueJWT(user.ID)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	refreshToken, err := h.userService.NewRefreshToken(user.ID)
	if err != nil {
		if errors.Is(err, services.ErrRefreshTokenGeneration) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := h.refreshTokenStore.SaveRefreshToken(r.Context(), refreshToken); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, LoginResponse{
		Token:        signedToken,
		RefreshToken: refreshToken.Token,
		User:         user,
	})
}

func (h *Handler) Token(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.RefreshToken == "" {
		http.Error(w, "refresh_token is required", http.StatusBadRequest)
		return
	}

	refreshToken, err := h.refreshTokenStore.GetRefreshToken(r.Context(), req.RefreshToken)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if refreshToken == nil || !refreshToken.IsActive || time.Now().After(refreshToken.ExpiresAt) {
		http.Error(w, "invalid refresh token", http.StatusUnauthorized)
		return
	}

	if err := h.refreshTokenStore.DeactivateRefreshToken(r.Context(), req.RefreshToken); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	jwtToken, err := h.issueJWT(refreshToken.UserID)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	newRefreshToken, err := h.userService.NewRefreshToken(refreshToken.UserID)
	if err != nil {
		if errors.Is(err, services.ErrRefreshTokenGeneration) {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if err := h.refreshTokenStore.SaveRefreshToken(r.Context(), newRefreshToken); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"token":         jwtToken,
		"refresh_token": newRefreshToken.Token,
	})
}
