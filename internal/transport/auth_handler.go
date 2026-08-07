package transport

import (
	"checkout-api/internal/jwt_validator"
	"encoding/json"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// SignUp handles POST /signup — creates a new user account.
func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// basic validation
	if strings.TrimSpace(req.Email) == "" || strings.TrimSpace(req.Password) == "" {
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	// Validate email format using Go's built-in mail parser
	if _, err := mail.ParseAddress(req.Email); err != nil {
		http.Error(w, "Invalid email format", http.StatusBadRequest)
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email)) // Normalize email

	// Hash the password right here
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	// Pass the hashed string to the database, NOT req.Password
	err = h.store.CreateUser(r.Context(), req.Email, string(hash))
	if err != nil {
		http.Error(w, "Username already exists or database error", http.StatusConflict)
		return
	}

	// return success
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte(`{"message":"User created successfully"}`))
}

func (h *Handler) LoginUser(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	// Validate email format
	if _, err := mail.ParseAddress(req.Email); err != nil {
		http.Error(w, "Invalid email format", http.StatusBadRequest)
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email)) // Normalize email

	user, err := h.store.FindUserByEmail(r.Context(), req.Email)
	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword(user.Hash, []byte(req.Password)); err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	// Issue 15-minute JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		Subject:   strconv.Itoa(user.ID),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	})
	signedString, err := token.SignedString([]byte(jwt_validator.Secret))
	if err != nil {
		http.Error(w, "Failed to sign token", http.StatusInternalServerError)
		return
	}

	// Issue CSPRNG Refresh Token
	refreshToken, err := jwt_validator.GenerateCSPRNGToken()
	if err != nil {
		http.Error(w, "Failed to generate refresh token", http.StatusInternalServerError)
		return
	}
	h.store.SaveRefreshToken(r.Context(), user.ID, refreshToken, time.Now().Add(7*24*time.Hour))

	resp := AuthResponse{
		JWT:          signedString,
		RefreshToken: refreshToken, // or newToken in IssueJWT
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) IssueJWT(w http.ResponseWriter, r *http.Request) {
	oldToken := r.URL.Query().Get("refresh_token")
	if oldToken == "" {
		http.Error(w, "missing refresh token", http.StatusBadRequest)
		return
	}

	record, err := h.store.GetRefreshToken(r.Context(), oldToken)
	if err != nil || !record.IsActive || record.ExpiresAt.Before(time.Now()) {
		http.Error(w, "invalid or expired refresh token", http.StatusUnauthorized)
		return
	}

	// Rotate: Revoke old, issue new
	h.store.RevokeRefreshToken(r.Context(), oldToken)
	newToken, _ := jwt_validator.GenerateCSPRNGToken()
	h.store.SaveRefreshToken(r.Context(), record.UserID, newToken, time.Now().Add(7*24*time.Hour))

	// Issue new JWT
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		Subject:   strconv.Itoa(record.UserID),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	})
	signedString, err := jwtToken.SignedString([]byte(jwt_validator.Secret))
	if err != nil {
		http.Error(w, "failed to sign token", http.StatusInternalServerError)
		return
	}

	resp := AuthResponse{
		JWT:          signedString,
		RefreshToken: newToken,
	}
	writeJSON(w, http.StatusOK, resp)
}
