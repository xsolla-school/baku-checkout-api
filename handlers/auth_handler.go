package handlers

import (
	"checkout-api/models"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const refreshTokenTTL = time.Hour * 24

type UserAuth interface {
	CreateUser(ctx context.Context, username string, hash []byte) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	SaveRefreshToken(ctx context.Context, userID int, token string, expiresAt time.Time) error
	RotateRefreshToken(ctx context.Context, oldToken string, newToken string, newExpiresAt time.Time) (int, error)
}

type AccessTokenCreator interface {
	CreateAccessToken(userID int) (string, error)
	CreateRefreshToken() (string, error)
}

type ErrorMessageResponse struct {
	Message string `json:"message"`
}
type AuthHandler struct {
	userAuth     UserAuth
	tokenCreator AccessTokenCreator
}

func NewAuthHandler(userAuth UserAuth, accessTokenCreator AccessTokenCreator) *AuthHandler {
	return &AuthHandler{userAuth: userAuth, tokenCreator: accessTokenCreator}
}

func (h *AuthHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var user models.AuthRequest
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	existingUser, err := h.userAuth.GetUserByUsername(r.Context(), user.Username)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if existingUser != nil {
		http.Error(w, "Username already exists", http.StatusConflict)
		return
	}

	pwlen := len(user.Password)
	if pwlen < 12 || pwlen > 25 {
		writeJson(w, http.StatusUnprocessableEntity, ErrorMessageResponse{
			Message: "password must be between 12 and 25 characters",
		})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	createdUser, err := h.userAuth.CreateUser(r.Context(), user.Username, hash)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if createdUser == nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	accessToken, err := h.tokenCreator.CreateAccessToken(createdUser.ID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if accessToken == "" {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	refreshToken, err := h.tokenCreator.CreateRefreshToken()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	refreshExpiresAt := time.Now().Add(refreshTokenTTL)
	err = h.userAuth.SaveRefreshToken(r.Context(), createdUser.ID, refreshToken, refreshExpiresAt)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusCreated, map[string]any{
		"message":       "register successful",
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    900,
		"user": map[string]any{
			"id":       createdUser.ID,
			"username": createdUser.Username,
		},
	})
	return
}

func (h *AuthHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var user models.AuthRequest
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	existingUser, err := h.userAuth.GetUserByUsername(r.Context(), user.Username)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if existingUser == nil {
		http.Error(w, "invalid username or password", http.StatusUnauthorized)
		return
	}

	err = bcrypt.CompareHashAndPassword(
		existingUser.Password,
		[]byte(user.Password),
	)
	if err != nil {
		http.Error(w, "invalid username or password", http.StatusUnauthorized)
		return
	}

	accessToken, err := h.tokenCreator.CreateAccessToken(existingUser.ID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if accessToken == "" {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	refreshToken, err := h.tokenCreator.CreateRefreshToken()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	refreshExpiresAt := time.Now().Add(refreshTokenTTL)
	err = h.userAuth.SaveRefreshToken(r.Context(), existingUser.ID, refreshToken, refreshExpiresAt)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, map[string]any{
		"message":       "login successful",
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"token_type":    "Bearer",
		"expires_in":    900,
		"user": map[string]any{
			"id":       existingUser.ID,
			"username": existingUser.Username,
		},
	})
}

func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var request models.RefreshTokenRequest

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	oldRefreshToken := strings.TrimSpace(request.RefreshToken)
	if oldRefreshToken == "" {
		http.Error(w, "refresh token is required", http.StatusBadRequest)
		return
	}

	newRefreshToken, err := h.tokenCreator.CreateRefreshToken()
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	userID, err := h.userAuth.RotateRefreshToken(r.Context(), oldRefreshToken, newRefreshToken, time.Now().Add(refreshTokenTTL))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if userID == 0 {
		http.Error(w, "invalid refresh token", http.StatusUnauthorized)
		return
	}

	accessToken, err := h.tokenCreator.CreateAccessToken(userID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, map[string]any{
		"access_token":  accessToken,
		"refresh_token": newRefreshToken,
		"token_type":    "Bearer",
		"expires_in":    900,
	})
}
