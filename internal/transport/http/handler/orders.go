package handler

import (
	"checkout-api/internal/httputil"
	"checkout-api/internal/services"
	"checkout-api/internal/transport/http/middleware"
	"errors"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

type OrderHandler struct {
	Service *services.OrderService
}

func NewOrderHandler(s *services.OrderService) *OrderHandler {
	return &OrderHandler{
		Service: s,
	}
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

type createOrderRequest struct {
	UserID int `json:"user_id"`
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

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}
	order, err := h.Service.CheckoutOrder(
		r.Context(),
		services.CheckoutInput{
			UserID:         userID,
			IdempotencyKey: r.Header.Get("Idempotency-Key"),
			Payment:        paymentWithRetry,
		},
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusCreated, order)
}
func (h *OrderHandler) Get(w http.ResponseWriter, r *http.Request) {
	order, err := h.Service.GetOrderByID(
		r.Context(),
		r.PathValue("id"),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusOK, order)
}

func (h *OrderHandler) GetOrderHistoryByUserID(w http.ResponseWriter, r *http.Request) {
	
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "user not authenticated")
		return
	}
	orders, err := h.Service.GetOrderHistoryByUserID(
		r.Context(),
		userID,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusOK, orders)
}
func (h *OrderHandler) CancelOrder(w http.ResponseWriter, r *http.Request) {
	order, err := h.Service.CancelOrder(
		r.Context(),
		r.PathValue("id"),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	
	httputil.WriteJSON(w, http.StatusOK, order)
}
func parsePathUserID(r *http.Request) (int, error) {
	raw := r.PathValue("id")
	if raw == "" {
		return 0, simpleErr("user id is required")
	}
	
	id, err := strconv.Atoi(raw)
	if err != nil || id <= 0 {
		return 0, simpleErr("user id must be a positive integer")
	}
	
	return id, nil
}
