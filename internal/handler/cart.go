package handler

import (
	
	"checkout-api/internal/repository/memory"
	"checkout-api/pkg/httputil"
	"net/http"
	"strconv"
)

type CartHandler struct {
	Store *memory.Store
}

func NewCartHandler(s *memory.Store) *CartHandler {
	return &CartHandler{Store: s}
}

type addCartItemRequest struct {
	UserID   int    `json:"user_id"`
	ItemID   string `json:"item_id"`
	Quantity int    `json:"quantity"`
}

func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	var req addCartItemRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if req.UserID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	if req.ItemID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "item_id is required")
		return
	}
	if req.Quantity <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "quantity must be greater than zero")
		return
	}
	
	cart, err := h.Store.AddCartItem(req.UserID, req.ItemID, req.Quantity)
	if err != nil {
		writeStoreError(w, err)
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
	cart := h.Store.GetCart(userID)
	httputil.WriteJSON(w, http.StatusOK, cart)
}

type patchCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

func (h *CartHandler) PatchItem(w http.ResponseWriter, r *http.Request) {
	itemID := r.PathValue("id")
	
	var req patchCartItemRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if req.UserID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	
	cart, err := h.Store.UpdateCartItemQty(req.UserID, itemID, req.Quantity)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cart)
}

func (h *CartHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	itemID := r.PathValue("id")
	
	userID, err := parseUserIDQuery(r)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	
	cart, err := h.Store.RemoveCartItem(userID, itemID)
	if err != nil {
		writeStoreError(w, err)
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
	h.Store.ClearCart(userID)
	httputil.WriteJSON(w, http.StatusNoContent, nil)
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
