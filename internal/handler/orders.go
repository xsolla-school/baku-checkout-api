package handler

import (
	"checkout-api/internal/repository/memory"
	"checkout-api/pkg/httputil"
	"errors"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

type OrderHandler struct {
	Store *memory.Store
}

func NewOrderHandler(s *memory.Store) *OrderHandler {
	return &OrderHandler{Store: s}
}

func mockPayment(total float64) error {
	if total <= 0 {
		return nil
	}
	if rand.Intn(100) < 2 { // ~2% simulated decline rate
		return errPaymentDeclined
	}
	return nil
}
func paymentWithRetry(total float64) error {
	backoff := 100 * time.Millisecond
	
	for attempt := 1; attempt <= 3; attempt++ {
		err := mockPayment(total)
		if err == nil {
			return nil
		}
		if attempt < 3 {
			time.Sleep(backoff)
			backoff *= 2
		}
	}
	return errPaymentDeclined
}

var errPaymentDeclined = errors.New("payment declined")

type createOrderRequest struct {
	UserID int `json:"user_id"`
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createOrderRequest
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}
	if req.UserID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		httputil.WriteError(w, http.StatusBadRequest, "Idempotency-Key header is required")
		return
	}
	
	order, err := h.Store.CheckoutCart(req.UserID, idempotencyKey, paymentWithRetry)
	if err != nil {
		switch {
		case errors.Is(err, memory.ErrCartEmpty):
			httputil.WriteError(w, http.StatusBadRequest, "cart is empty")
		case errors.Is(err, memory.ErrInsufficientQty):
			httputil.WriteError(w, http.StatusConflict, "insufficient stock for one or more items")
		case errors.Is(err, memory.ErrNotFound):
			httputil.WriteError(w, http.StatusBadRequest, "cart references an item that no longer exists")
		case errors.Is(err, errPaymentDeclined):
			httputil.WriteError(w, http.StatusPaymentRequired, "payment declined")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, fmt.Sprintf("checkout failed: %v", err))
		}
		return
	}
	
	httputil.WriteJSON(w, http.StatusCreated, order)
}
func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	order, err := h.Store.GetOrder(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) ListForUser(w http.ResponseWriter, r *http.Request) {
	userID, err := parsePathUserID(r)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	orders := h.Store.GetUserOrders(userID)
	httputil.WriteJSON(w, http.StatusOK, orders)
}
func (h *OrderHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	order, err := h.Store.CancelOrder(id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, order)
}
func parsePathUserID(r *http.Request) (int, error) {
	raw := r.PathValue("id")
	if raw == "" {
		return 0, simpleErr("user id is required")
	}
	var id int
	if _, err := fmt.Sscanf(raw, "%d", &id); err != nil || id <= 0 {
		return 0, simpleErr("user id must be a positive integer")
	}
	return id, nil
}
