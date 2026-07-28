package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type Handler struct {
	itemStore ItemStore
}

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrdersByUser(id int) []*models.Order
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}
func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	items := handler.itemStore.GetItems()
	category := request.URL.Query().Get("category")
	if category != "" {
		filtered := make([]*models.Item, 0)
		for _, item := range items {
			if item.Category == category {
				filtered = append(filtered, item)
			}
			items = filtered
		}
	}
	sortBy := request.URL.Query().Get("sort")
	if sortBy == "price" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price < items[j].Price
		})
	}
	writer.Header().Set("Cache-Control", "public, max-age=60")
	writeJson(writer, http.StatusOK, items)
}

func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	idStr := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "Invalid item ID", http.StatusBadRequest)
		return
	}
	
	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(writer, "Item not found", http.StatusNotFound)
		return
	}
	
	writeJson(writer, http.StatusOK, item)
}

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func (handler *Handler) CreateOrder(w http.ResponseWriter, req *http.Request) {
	if req.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	var request CreateOrderRequest
	
	err := json.NewDecoder(req.Body).Decode(&request)
	if err != nil {
		http.Error(w, "Json is Invalid", http.StatusBadRequest)
		return
	}
	
	var total int
	var lineItems []models.LineItem
	
	for _, item := range request.Items {
		
		storeItem := handler.itemStore.GetItem(item.ItemID)
		
		if storeItem == nil {
			http.Error(w, "Item not found", http.StatusNotFound)
			return
		}
		
		if item.Quantity > storeItem.StockSize {
			http.Error(w, "Not enough stock", http.StatusBadRequest)
			return
		}
		
		subtotal := storeItem.Price * item.Quantity
		total += subtotal
		
		lineItem := models.LineItem{
			ItemID:   storeItem.ID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		}
		
		lineItems = append(lineItems, lineItem)
		
		storeItem.StockSize -= item.Quantity
	}
	//if err := processPayment(); err != nil {
	//	http.Error(w, "Payment failed", http.StatusInternalServerError)
	//	return
	//}
	order := handler.itemStore.CreateOrder(
		request.UserID,
		lineItems,
		total,
		"PAID",
	)
	
	writeJson(w, http.StatusCreated, order)
}

func (handler *Handler) GetOrdersByUser(w http.ResponseWriter, request *http.Request) {
	
	path := request.URL.Path
	
	id := strings.TrimPrefix(path, "/users/")
	id = strings.TrimSuffix(id, "/orders")
	
	userID, err := strconv.Atoi(id)
	
	if err != nil {
		http.Error(w, "Invalid User id", http.StatusBadRequest)
	}
	orders := handler.itemStore.GetOrdersByUser(userID)
	writeJson(w, http.StatusOK, orders)
	
}
func mockPayment() error {
	if rand.Intn(2) == 0 {
		return errors.New("payment Failed")
	}
	return nil
}

func processPayment() error {
	backoff := 100 * time.Millisecond
	
	for attempt := 1; attempt <= 3; attempt++ {
		err := mockPayment()
		if err == nil {
			return nil
		}
		if attempt == 3 {
			return err
		}
		time.Sleep(backoff)
		backoff *= 2
		
	}
	return errors.New("payment failed")
}
func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
