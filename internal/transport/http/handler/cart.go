package handler

import (
	"checkout-api/internal/services"
	"checkout-api/pkg/httputil"
	"net/http"
	"strconv"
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
	UserID   int    `json:"user_id"`
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
}

func (h *CartHandler) AddCartItem(w http.ResponseWriter, r *http.Request) {
	var req addCartItemRequest
	
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	
	cart, err := h.Service.AddCartItem(
		r.Context(),
		req.UserID,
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
	userID, err := parseUserIDQuery(r)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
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
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

func (h *CartHandler) PatchItem(w http.ResponseWriter, r *http.Request) {
	var req patchCartItemRequest
	
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	
	cart, err := h.Service.UpdateCartItem(
		r.Context(),
		services.UpdateCartItemInput{
			UserID:   req.UserID,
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
	userID, err := parseUserIDQuery(r)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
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
	userID, err := parseUserIDQuery(r)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	
	if err := h.Service.ClearCart(r.Context(), userID); err != nil {
		writeServiceError(w, err)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}

func parseUserIDQuery(r *http.Request) (int, error) {
	raw := r.URL.Query().Get("user_id")
	if raw == "" {
		return 0, errUserIDRequired
	}
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, errUserIDInvalid
	}
	return id, nil
}

var (
	errUserIDRequired = simpleErr("user_id query parameter is required")
	errUserIDInvalid  = simpleErr("user_id must be a positive integer")
)

type simpleErr string

func (e simpleErr) Error() string { return string(e) }
