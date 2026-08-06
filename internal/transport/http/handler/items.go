package handler

import (
	"checkout-api/internal/httputil"
	"checkout-api/internal/services"
	"errors"
	"log"
	"net/http"
)

type ItemHandler struct {
	Service *services.ItemService
}

func NewItemHandler(s *services.ItemService) *ItemHandler {
	return &ItemHandler{
		Service: s,
	}
}

type createItemRequest struct {
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
}

func (h *ItemHandler) CreateItem(w http.ResponseWriter, r *http.Request) {
	var req createItemRequest
	
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	
	item, err := h.Service.CreateItem(r.Context(), services.CreateItemInput{
		Name:     req.Name,
		Category: req.Category,
		Price:    req.Price,
		Stock:    req.Stock,
	})
	if err != nil {
		log.Printf("CreateItem error: %+v", err)
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusCreated, item)
}
func (h *ItemHandler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	item, err := h.Service.GetItemByID(
		r.Context(),
		r.PathValue("id"),
	)
	if err != nil {
		writeServiceError(w, err)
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

func (h *ItemHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	
	var req putItemRequest
	
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	
	item, err := h.Service.UpdateItem(r.Context(), services.UpdateItemInput{
		ID:       id,
		Name:     req.Name,
		Category: req.Category,
		Price:    req.Price,
		Stock:    req.Stock,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusOK, item)
}

func (h *ItemHandler) Delete(w http.ResponseWriter, r *http.Request) {
	err := h.Service.DeleteItem(
		r.Context(),
		r.PathValue("id"),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	w.WriteHeader(http.StatusNoContent)
}

type patchItemRequest struct {
	Name     *string  `json:"name"`
	Category *string  `json:"category"`
	Price    *float64 `json:"price"`
	Stock    *int     `json:"stock"`
}

func (h *ItemHandler) FilterItemsByCategoryAndSortBy(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	sortBy := r.URL.Query().Get("sort")
	
	items, err := h.Service.FilterItemsByCategoryAndSortBy(
		r.Context(),
		category,
		sortBy,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	w.Header().Set("Cache-Control", "public, max-age=60")
	
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *ItemHandler) PatchItem(w http.ResponseWriter, r *http.Request) {
	var req patchItemRequest
	
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	
	item, err := h.Service.PatchItem(
		r.Context(),
		services.PatchItemInput{
			ID:       r.PathValue("id"),
			Name:     req.Name,
			Category: req.Category,
			Price:    req.Price,
			Stock:    req.Stock,
		},
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusOK, item)
}
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	
	case errors.Is(err, services.ErrInvalidInput):
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
	
	case errors.Is(err, services.ErrItemUnavailable):
		httputil.WriteError(w, http.StatusNotFound, err.Error())
	
	case errors.Is(err, services.ErrResourceAlreadyExists):
		httputil.WriteError(w, http.StatusConflict, err.Error())
	
	case errors.Is(err, services.ErrCartEmpty):
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
	
	case errors.Is(err, services.ErrInsufficientStock):
		httputil.WriteError(w, http.StatusConflict, err.Error())
	
	case errors.Is(err, services.ErrOrderNotFound):
		httputil.WriteError(w, http.StatusNotFound, err.Error())
	
	default:
		httputil.WriteError(w, http.StatusInternalServerError, "internal server error")
	}
}
