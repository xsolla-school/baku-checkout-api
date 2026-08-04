package handler

import (
	"checkout-api/internal/repository/memory"
	"checkout-api/pkg/httputil"
	"errors"
	"net/http"
	"strings"
)

type ItemHandler struct {
	Store *memory.Store
}

func NewItemHandler(s *memory.Store) *ItemHandler {
	return &ItemHandler{Store: s}
}

type createItemRequest struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

func (h *ItemHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createItemRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Price < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "price must not be negative")
		return
	}
	if req.Stock < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "stock must not be negative")
		return
	}
	
	item := h.Store.CreateItem(req.Name, req.Category, req.Price, req.Stock)
	httputil.WriteJSON(w, http.StatusCreated, item)
}

func (h *ItemHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	item, err := h.Store.GetItem(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

type putItemRequest struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

func (h *ItemHandler) Replace(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	
	var req putItemRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Price < 0 || req.Stock < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "price/stock must not be negative")
		return
	}
	
	item, err := h.Store.ReplaceItem(id, req.Name, req.Category, req.Price, req.Stock)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

type patchItemRequest struct {
	Name     *string  `json:"name"`
	Category *string  `json:"category"`
	Price    *float64 `json:"price"`
	Stock    *int     `json:"stock"`
}

func (h *ItemHandler) Patch(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	
	var req patchItemRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if req.Price != nil && *req.Price < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "price must not be negative")
		return
	}
	if req.Stock != nil && *req.Stock < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "stock must not be negative")
		return
	}
	
	item, err := h.Store.PatchItem(id, memory.ItemPatch{
		Name:     req.Name,
		Category: req.Category,
		Price:    req.Price,
		Stock:    req.Stock,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

func (h *ItemHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := h.Store.DeleteItem(id); err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusNoContent, nil)
}

func (h *ItemHandler) List(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	sortBy := r.URL.Query().Get("sort")
	
	items := h.Store.ListItems(category, sortBy)
	
	w.Header().Set("Cache-Control", "public, max-age=60")
	httputil.WriteJSON(w, http.StatusOK, items)
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, memory.ErrNotFound):
		httputil.WriteError(w, http.StatusNotFound, "not found")
	case errors.Is(err, memory.ErrCartEmpty):
		httputil.WriteError(w, http.StatusBadRequest, "cart is empty")
	case errors.Is(err, memory.ErrInsufficientQty):
		httputil.WriteError(w, http.StatusConflict, "insufficient stock")
	case errors.Is(err, memory.ErrInvalidQty):
		httputil.WriteError(w, http.StatusBadRequest, "quantity must be greater than zero")
	default:
		httputil.WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
