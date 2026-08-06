package handlers

import (
	"context"
	"net/http"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeJSON[CreateUserRequest](w, r)
	if !ok {
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	user, err := h.itemStore.CreateUser(r.Context(), request.Email, hash)
	if err != nil {
		writeError(w, http.StatusConflict, "email already taken")
		return
	}

	tokens, err := h.issueTokenPair(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}

	writeJSON(w, http.StatusCreated, newCreateUserResponse(user, tokens))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeJSON[LoginRequest](w, r)
	if !ok {
		return
	}

	user, err := h.itemStore.GetUserByEmail(r.Context(), request.Email)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	if err := bcrypt.CompareHashAndPassword(user.Hash, []byte(request.Password)); err != nil {
		writeError(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	tokens, err := h.issueTokenPair(r.Context(), user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}

	writeJSON(w, http.StatusOK, tokens)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	request, ok := decodeJSON[RefreshRequest](w, r)
	if !ok {
		return
	}

	h.rotate(w, r, request.RefreshToken)
}

func (h *Handler) RefreshFromHeader(w http.ResponseWriter, r *http.Request) {
	raw, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || raw == "" {
		writeError(w, http.StatusUnauthorized, "missing bearer token")
		return
	}

	h.rotate(w, r, raw)
}

func (h *Handler) rotate(w http.ResponseWriter, r *http.Request, presented string) {
	refresh, err := h.tokens.IssueRefresh()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}

	userID, err := h.itemStore.RotateRefreshToken(
		r.Context(),
		h.tokens.HashRefresh(presented),
		refresh.Hash,
		refresh.ExpiresAt)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid refresh token")
		return
	}

	token, err := h.tokens.Issue(userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to issue token")
		return
	}

	// A GET response is cacheable by default; these are credentials.
	w.Header().Set("Cache-Control", "no-store")

	writeJSON(w, http.StatusOK, TokenResponse{
		Token:        token,
		RefreshToken: refresh.Token,
	})
}

func (h *Handler) issueTokenPair(ctx context.Context, userID int) (TokenResponse, error) {
	token, err := h.tokens.Issue(userID)
	if err != nil {
		return TokenResponse{}, err
	}

	refresh, err := h.tokens.IssueRefresh()
	if err != nil {
		return TokenResponse{}, err
	}

	if err := h.itemStore.CreateRefreshToken(ctx, userID, refresh.Hash, refresh.ExpiresAt); err != nil {
		return TokenResponse{}, err
	}

	return TokenResponse{
		Token:        token,
		RefreshToken: refresh.Token,
	}, nil
}

func (h *Handler) GetUserByEmail(w http.ResponseWriter, r *http.Request) {
	email := r.PathValue("email")
	if _, err := mail.ParseAddress(email); err != nil {
		writeError(w, http.StatusBadRequest, "invalid email")
		return
	}

	user, err := h.itemStore.GetUserByEmail(r.Context(), email)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}

	writeJSON(w, http.StatusOK, newUserResponse(user))
}
