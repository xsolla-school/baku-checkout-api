package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"checkout-api/models"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func generateJWT(userID int) (string, error) {
	secret := []byte(os.Getenv("JWT_SECRET"))
	if len(secret) == 0 {
		return "", errors.New("JWT_SECRET environment variable is missing")
	}
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(15 * time.Minute).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(secret)
}

func generateSecureRefreshToken() (string, error) {
	b := make([]byte, 32) // 256 bits
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (handler *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Username == "" || req.Email == "" || req.Password == "" {
		http.Error(w, "Username, email, and password are required", http.StatusBadRequest)
		return
	}

	user, err := handler.itemStore.CreateUser(req.Username, req.Email, req.Password)
	if err != nil {
		http.Error(w, "Failed to create user (username or email may already exist)", http.StatusBadRequest)
		return
	}

	token, err := generateJWT(user.ID)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	refreshToken, err := generateSecureRefreshToken()
	if err != nil {
		http.Error(w, "Failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	if err := handler.itemStore.SaveRefreshToken(user.ID, refreshToken, expiresAt); err != nil {
		http.Error(w, "Failed to save refresh token", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusCreated, models.AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         *user,
	})
}

func (handler *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	user, err := handler.itemStore.GetUserByEmail(req.Email)
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	accessToken, err := generateJWT(user.ID)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	refreshToken, err := generateSecureRefreshToken()
	if err != nil {
		http.Error(w, "Failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	if err := handler.itemStore.SaveRefreshToken(user.ID, refreshToken, expiresAt); err != nil {
		http.Error(w, "Failed to save refresh token", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, models.AuthResponse{
		Token:        accessToken,
		RefreshToken: refreshToken,
		User:         *user,
	})
}

func (handler *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	refreshTokenStr := r.Header.Get("X-Refresh-Token")
	if refreshTokenStr == "" {
		refreshTokenStr = r.URL.Query().Get("refresh_token")
	}

	if refreshTokenStr == "" {
		http.Error(w, "Missing refresh token", http.StatusBadRequest)
		return
	}

	tokenRecord, err := handler.itemStore.GetRefreshToken(refreshTokenStr)
	if err != nil || tokenRecord.Revoked || time.Now().After(tokenRecord.ExpiresAt) {
		http.Error(w, "Invalid or expired refresh token", http.StatusUnauthorized)
		return
	}

	if err := handler.itemStore.RevokeRefreshToken(refreshTokenStr); err != nil {
		http.Error(w, "Failed to revoke old token", http.StatusInternalServerError)
		return
	}

	newAccessToken, err := generateJWT(tokenRecord.UserID)
	if err != nil {
		http.Error(w, "Failed to generate new JWT", http.StatusInternalServerError)
		return
	}

	newRefreshToken, err := generateSecureRefreshToken()
	if err != nil {
		http.Error(w, "Failed to generate new refresh token", http.StatusInternalServerError)
		return
	}

	newExpiresAt := time.Now().Add(7 * 24 * time.Hour)
	if err := handler.itemStore.SaveRefreshToken(tokenRecord.UserID, newRefreshToken, newExpiresAt); err != nil {
		http.Error(w, "Failed to save new refresh token", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, models.RefreshTokenResponse{
		Token:        newAccessToken,
		RefreshToken: newRefreshToken,
	})
}
