package handlers

import (
	"checkout-api/models"
	"checkout-api/payment"
	"encoding/json"
	"errors"
	"time"

	// "fmt"

	"io"
	"net/http"
	"strconv"
	"strings"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	UpdateOrderStatus(orderID int, status string) *models.Order  
	GetOrderByUserID(userId int) []*models.Order 
	GetOrders() []*models.Order 

}

type Handler struct {
	itemStore ItemStore
	paymentService payment.PaymentService
}

func NewHandler(itemStore ItemStore, paymentService payment.PaymentService) *Handler {
	return &Handler{
		itemStore: itemStore,
		paymentService: paymentService,
	}
}
func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	items := handler.itemStore.GetItems()
	writeJson(writer, http.StatusOK, items)
}

func (handler *Handler) GetItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	path := request.URL.Path
	id, err := strconv.Atoi(strings.Trim(path, "/items/"))
	if err != nil {
		http.Error(writer,http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(id)

	if item == nil{
		http.Error(writer,http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}

	writeJson(writer,http.StatusOK,item)
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	var order models.Order
	err := json.NewDecoder(request.Body).Decode(&order)
	if err != nil {
		if errors.Is(err, io.EOF) {
			http.Error(writer, "Request body cannot be empty", http.StatusBadRequest)
			return
		}
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	total := 0
	for _, lineItem := range order.Items {
		item := handler.itemStore.GetItem(lineItem.ItemID)
		if item == nil {
			http.Error(writer, "not found", http.StatusBadRequest)
			return
		}
		total += item.Price * lineItem.Quantity
	}
	createdOrder := handler.itemStore.CreateOrder(order.UserID, order.Items, total, "created")
	

	for  err := handler.paymentService.Charge(createdOrder.UserID, createdOrder.ID); err != nil;{

    		createdOrder = handler.itemStore.UpdateOrderStatus(order.ID, "failed")
			exp := 2
			time.Sleep(time.Duration(exp) * time.Second)
			exp = exp * exp

    		// writeJson(writer, http.StatusPaymentRequired, failedOrder)
    		// return
	}
	
	paidOrder := handler.itemStore.UpdateOrderStatus(createdOrder.ID, "paid")
	writeJson(writer, http.StatusCreated, paidOrder)
	
}


func (handler *Handler) GetOrderByUserID(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(request.PathValue("id"))
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest),
			http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetOrderByUserID(id)

	if orders == nil {
		http.Error(writer, http.StatusText(http.StatusNotFound),
			http.StatusNotFound)
		return
	}
	
	writeJson(writer,http.StatusOK,orders)
	
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
