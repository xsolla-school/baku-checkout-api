package middleware

import (
	"checkout-api/internal/auth"
	"checkout-api/internal/services"
	"encoding/json"
	"errors"
	"net/http"
	
	"checkout-api/internal/httputil"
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

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type authResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	User         struct {
		ID    int    `json:"id"`
		Email string `json:"email"`
	} `json:"user"`
}

type refreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	
	if err := auth.ValidateCredentials(auth.CredentialsInput{
		Email:    req.Email,
		Password: req.Password,
	}); err != nil {
		writeValidationError(w, err)
		return
	}
	
	accessToken, refreshToken, user, err := h.authService.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrEmailAlreadyExists) {
			httputil.WriteError(w, http.StatusConflict, "email already registered")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not register user")
		return
	}
	
	resp := authResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}
	resp.User.ID = user.ID
	resp.User.Email = user.Email
	
	 httputil.WriteJSON(w, http.StatusCreated, resp)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req credentialsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	
	if err := auth.ValidateCredentials(auth.CredentialsInput{
		Email:    req.Email,
		Password: req.Password,
	}); err != nil {
		writeValidationError(w, err)
		return
	}
	
	accessToken, refreshToken, user, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			httputil.WriteError(w, http.StatusUnauthorized, "invalid email or password")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not log in")
		return
	}
	
	resp := authResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}
	resp.User.ID = user.ID
	resp.User.Email = user.Email
	
	httputil.WriteJSON(w, http.StatusOK, resp)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	
	if req.RefreshToken == "" {
		httputil.WriteError(w, http.StatusBadRequest, "refresh_token is required")
		return
	}
	
	accessToken, refreshToken, err := h.authService.RefreshTokens(r.Context(), req.RefreshToken)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrInvalidRefreshToken):
			httputil.WriteError(w, http.StatusUnauthorized, "invalid refresh token")
		case errors.Is(err, services.ErrRefreshTokenExpired):
			httputil.WriteError(w, http.StatusUnauthorized, "refresh token expired")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not refresh tokens")
		}
		return
	}
	
	httputil.WriteJSON(w, http.StatusOK, refreshResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}
	
	if err := h.authService.RevokeAllUserTokens(r.Context(), userID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not logout")
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}



func writeValidationError(w http.ResponseWriter, err error) {
	var verrs auth.Errors
	if errors.As(err, &verrs) {
		httputil.WriteJSON(w, http.StatusBadRequest, map[string]any{"errors": verrs})
		return
	}
	httputil.WriteError(w, http.StatusBadRequest, err.Error())
}