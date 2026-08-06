package handler

import (
	"checkout-api/internal/httputil"
	"checkout-api/internal/services"
	"checkout-api/internal/transport/http/middleware"
	"net/http"
)

type CartHandler struct {
	Service *services.CartService
}

func NewCartHandler(s *services.CartService) *CartHandler {
	return &CartHandler{
		Service: s,
	}
}

type addCartItemRequest struct {
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
}

func (h *CartHandler) AddCartItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}
	
	var req addCartItemRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	
	cart, err := h.Service.AddCartItem(
		r.Context(),
		userID,
		req.ItemID,
		req.Quantity,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusCreated, cart)
}

func (h *CartHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}
	
	cart, err := h.Service.GetCart(r.Context(), userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusOK, cart)
}

type patchCartItemRequest struct {
	Quantity int `json:"quantity"`
}

func (h *CartHandler) PatchItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}
	
	var req patchCartItemRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	
	cart, err := h.Service.UpdateCartItem(
		r.Context(),
		services.UpdateCartItemInput{
			UserID:   userID,
			ItemID:   r.PathValue("id"),
			Quantity: req.Quantity,
		},
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusOK, cart)
}

func (h *CartHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}
	
	cart, err := h.Service.RemoveCartItem(
		r.Context(),
		userID,
		r.PathValue("id"),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusOK, cart)
}

func (h *CartHandler) ClearCart(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}
	
	if err := h.Service.ClearCart(r.Context(), userID); err != nil {
		writeServiceError(w, err)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}
var (
	errUserIDRequired = simpleErr("user_id query parameter is required")
	errUserIDInvalid  = simpleErr("user_id must be a positive integer")
)

type simpleErr string

func (e simpleErr) Error() string { return string(e) }