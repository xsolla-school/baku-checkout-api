package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"strconv"
	"time"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems(category string, sort string) []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	CreateOrderRequest(userID int) ([]*models.Order, error)
	//MockPayment() bool
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}
func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	queryParams := request.URL.Query()
	category := queryParams.Get("category")
	sort := queryParams.Get("sort")

	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	items := handler.itemStore.GetItems(category, sort)
	writeJson(writer, http.StatusOK, items)
}

func (handler *Handler) GetItem(writer http.ResponseWriter, request *http.Request) {
	idStr := request.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
	}

	if request.Method != "GET" {
		http.Error(writer, "wrong method",
			http.StatusMethodNotAllowed)
		return
	}

	item := handler.itemStore.GetItem(id)
	writeJson(writer, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	// First check the HTTP method
	if request.Method != http.MethodPost {
		http.Error(writer, "Wrong request method", http.StatusMethodNotAllowed)
	}

	// First of all creating a structure to store only the needed data form the request with the json equivalents
	var req struct {
		UserID int `json:"user_id"`
		Items  []struct {
			ItemID   int `json:"item_id"`
			Quantity int `json:"quantity"`
		} `json:"items"`
	}

	// Decoding it from json to
	err := json.NewDecoder(request.Body).Decode(&req)
	if err != nil {
		http.Error(writer, "Invalid request", http.StatusBadRequest)
		return
	}

	// Checking if Body is empty
	if request.Body == nil {
		http.Error(writer, "Body cannot be empty", http.StatusBadRequest)
	}

	// initialize total Price
	totalPrice := 0
	// creating the Items list for current user
	var currentItems []models.LineItem

	// Looping through
	for _, item := range req.Items {

		// Quantity check
		if item.Quantity < 0 {
			http.Error(writer, "Quantity cannot be negative", http.StatusBadRequest)
			return
		}

		// Getting the actual item from the storage
		baseItem := handler.itemStore.GetItem(item.ItemID)
		if baseItem != nil {
			linePrice := baseItem.Price * item.Quantity
			totalPrice += linePrice
			currentItems = append(currentItems, models.LineItem{
				ItemID:   item.ItemID,
				Quantity: item.Quantity,
				Price:    linePrice,
			})
		} else {
			http.Error(writer, "Item not found", http.StatusBadRequest)
			return
		}

	}
	paymentRes := PaymentProcess()
	if paymentRes != nil {
		http.Error(writer, "Payment process failed", http.StatusInternalServerError)
		return
	}
	newOrder := handler.itemStore.CreateOrder(req.UserID, currentItems, totalPrice, "paid")

	writer.Header().Set("Cache-Control", "max-age=86400")
	writeJson(writer, http.StatusCreated, newOrder)
	return
}

func mockPayment() bool {
	randVar := rand.Intn(2)
	return randVar == 1
}

func PaymentProcess() error {
	limit := 3
	backoff := 100
	for range limit {
		if mockPayment() {
			return nil
		}

		fmt.Printf("Failed trying again in %d seconds\n", backoff)
		time.Sleep(time.Duration(backoff) * time.Millisecond)
		backoff = backoff * 2
	}
	return fmt.Errorf("payment process failed")

}

func (handler *Handler) GetOrderByUserId(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Wrong request method", http.StatusMethodNotAllowed)
		return
	}

	userIDString := request.PathValue("id")
	userID, err := strconv.Atoi(userIDString)
	if err != nil {
		http.Error(writer, "Invalid user id", http.StatusBadRequest)
		return
	}

	orderList, err := handler.itemStore.CreateOrderRequest(userID)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, orderList)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
