package handlers

import (
	"checkout-api/dto"
	"checkout-api/models"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []*models.LineItem, total int, status string) *models.Order
	GetOrdersByUserId(userId int) []*models.Order
	GetOrderById(id int) *models.Order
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
	sortBy := queryParams.Get("sort")

	items := handler.itemStore.GetItems()
	sortedItems := make([]*models.Item, 0)

	if category != "" {
		for _, item := range items {
			if item.Category == category {
				sortedItems = append(sortedItems, item)
			}
		}
	} else {
		sortedItems = slices.Clone(items)
	}

	if sortBy != "" {
		if sortBy == "id" {
			slices.SortFunc(sortedItems, sortById)
		}

		if sortBy == "name" {
			slices.SortFunc(sortedItems, sortByName)
		}

		if sortBy == "price" {
			slices.SortFunc(sortedItems, sortByPrice)
		}
	}
	fmt.Println(sortedItems)

	writer.Header().Set("Cache-Control", "public, max-age=1500")
	fmt.Println("request sending")
	writeJson(writer, http.StatusOK, sortedItems)
}

func sortById(x, y *models.Item) int {
	if x.ID < y.ID {
		return -1
	}
	if x.ID > y.ID {
		return 1
	}
	return 0
}

func sortByName(x, y *models.Item) int {
	return strings.Compare(x.Name, y.Name)
}

func sortByPrice(x, y *models.Item) int {
	if x.Price < y.Price {
		return -1
	}
	if x.Price > y.Price {
		return 1
	}
	return 0
}
func (handler *Handler) GetItemByID(writer http.ResponseWriter, request *http.Request) {
	idStr := request.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "invalid item id", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(writer, "item not found", http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, item)
}
func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	var requestBody dto.CreateOrderRequest
	if err := json.NewDecoder(request.Body).Decode(&requestBody); err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	err := isRequestValid(requestBody)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	//fmt.Println(requestBody)

	for _, item := range requestBody.Items {
		storedItem := handler.itemStore.GetItem(item.ItemID)
		if storedItem == nil {
			http.Error(writer, "item not found", http.StatusBadRequest)
			return
		}

		item.Price = storedItem.Price
	}

	//fmt.Println(requestBody.Items[1].Price)

	orderTotalPrice := orderTotalPriceCalc(requestBody.Items)

	order := handler.itemStore.CreateOrder(requestBody.UserID, requestBody.Items, orderTotalPrice, "paid")
	writeJson(writer, http.StatusCreated, order)
}

func isRequestValid(requestBody dto.CreateOrderRequest) error {
	if requestBody.UserID <= 0 {
		return errors.New("invalid user id")
	}
	if len(requestBody.Items) < 1 {
		return errors.New("items must have at least 1 item")
	}

	for _, item := range requestBody.Items {
		if item.Quantity <= 0 {
			return errors.New("invalid quantity")
		}
		if item.ItemID <= 0 {
			return errors.New("invalid item id")
		}
	}

	return nil
}

func orderTotalPriceCalc(items []*models.LineItem) int {
	total := 0
	for _, lineItem := range items {
		total += lineItem.Quantity * lineItem.Price
	}
	return total
}

func (handler *Handler) GetOrdersByUserId(writer http.ResponseWriter, request *http.Request) {

	userIDStr := request.PathValue("id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}

	userOrders := handler.itemStore.GetOrdersByUserId(userID)
	if len(userOrders) == 0 || userOrders == nil {
		http.Error(writer, "user not found", http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, userOrders)
}

func (handler *Handler) MakePayment(writer http.ResponseWriter, request *http.Request) {
	const maxRetries = 5
	baseDelay := 100 * time.Millisecond
	maxDelay := 5 * time.Second
	orderIdStr := request.PathValue("id")
	orderId, err := strconv.Atoi(orderIdStr)

	if err != nil {
		http.Error(writer, "invalid order id", http.StatusBadRequest)
		return
	}

	order := handler.itemStore.GetOrderById(orderId)
	if order == nil {
		http.Error(writer, "order not found", http.StatusNotFound)
		return
	}

	for attempt := 0; attempt < maxRetries; attempt++ {
		err = makeMockPayment()
		if err == nil {
			break
		}
		if attempt == maxRetries-1 {
			writeJson(writer, http.StatusPaymentRequired, struct{ message string }{message: "Payment limit exceeded"})
			return
		}

		backoffTime := baseDelay * time.Duration(math.Pow(2, float64(attempt)))
		if backoffTime > maxDelay {
			backoffTime = maxDelay
		}

		fmt.Printf("Attempt %d failed, waiting %v before next retry...\n", attempt+1, backoffTime)
		time.Sleep(backoffTime)
	}

	order.Status = "paid"
	writeJson(writer, http.StatusOK, order)

}

func makeMockPayment() error {
	if rand.Intn(10) < 7 {
		return errors.New("temporary failure")
	}
	fmt.Println("Payment succeeded!")
	return nil
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
