package store

import (
	"checkout-api/models"
	"checkout-api/payment"
	"fmt"
	"sort"
	"sync"
)

type Store struct {
	mu          sync.Mutex
	Items       map[int]*models.Item
	Orders      map[int]*models.Order
	Users       map[int]*models.User
	NextOrderId int
	NextUserId  int
	NextItemId  int
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		Users:       make(map[int]*models.User),
		NextItemId:  4,
		NextUserId:  3,
		NextOrderId: 3,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Category:    "electronics",
		Description: "Laptop",
		Price:       120000,
		Stock:       10,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Category:    "electronics",
		Description: "Mouse",
		Price:       2500,
		Stock:       10,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Category:    "electronics",
		Description: "Keyboard",
		Price:       8000,
		Stock:       10,
	}

	store.Users[1] = &models.User{
		ID:        1,
		FirstName: "John",
		LastName:  "Smith",
	}

	store.Users[2] = &models.User{
		ID:        2,
		FirstName: "Jane",
		LastName:  "Smith",
	}

	store.Orders[1] = &models.Order{
		ID:     1,
		UserID: 1,
		Items: []models.LineItem{
			{
				ItemID:   1,
				Quantity: 1,
				Price:    120000,
			},
			{
				ItemID:   2,
				Quantity: 2,
				Price:    2500,
			},
		},
		TotalPrice: 125000,
		Status:     "paid",
	}

	store.Orders[2] = &models.Order{
		ID:     2,
		UserID: 1,
		Items: []models.LineItem{
			{
				ItemID:   3,
				Quantity: 3,
				Price:    8000,
			},
		},
		TotalPrice: 24000,
		Status:     "pending",
	}

	return store
}

func (store *Store) GetItems(filterRequest models.FilterRequest) []*models.Item {
	items := make([]*models.Item, 0, len(store.Items))

	for _, item := range store.Items {

		if filterRequest.Category != "" && item.Category != filterRequest.Category {

			continue
		}

		items = append(items, item)
	}

	if filterRequest.Sort == "price" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price < items[j].Price
		})
	}

	return items
}
func (store *Store) GetItemByID(id int) *models.Item {
	return store.Items[id]
}

func (store *Store) CreateOrder(userID int, items []models.LineItem) (*models.Order, error) {

	store.mu.Lock()
	defer store.mu.Unlock()

	total := 0

	for _, lineItem := range items {
		itm := store.GetItemByID(lineItem.ItemID)

		if itm == nil {
			return nil, fmt.Errorf("item %d not found", lineItem.ItemID)
		}

		if itm.Stock < lineItem.Quantity {
			return nil, fmt.Errorf("item %d is too low", lineItem.ItemID)
		}

		total += itm.Price * lineItem.Quantity

	}

	if err := payment.WithRetry(); err != nil {
		return nil, fmt.Errorf("could not process order: %w", err)
	}

	for _, lineItem := range items {
		itm := store.GetItemByID(lineItem.ItemID)

		err := store.updateStockInternal(itm.ID, itm.Stock-lineItem.Quantity)

		if err != nil {
			return nil, err
		}
	}

	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     "paid",
	}

	store.Orders[order.ID] = order
	store.NextOrderId++

	return order, nil
}

func (store *Store) GetOrderByID(id int) *models.Order {
	return store.Orders[id]
}

func (store *Store) GetUserOrders(id int) []*models.Order {

	orders := make([]*models.Order, 0, len(store.Orders))
	for _, order := range store.Orders {

		if order.UserID == id {
			orders = append(orders, order)
		}
	}

	return orders
}

func (store *Store) CancelOrder(orderId int) error {

	store.mu.Lock()
	defer store.mu.Unlock()

	order := store.GetOrderByID(orderId)

	if order == nil {
		return fmt.Errorf("order not found")
	}

	if err := payment.Refund(); err != nil {
		return fmt.Errorf("could not process Refund: %w", err)
	}

	for _, lineItem := range order.Items {
		existItem := store.GetItemByID(lineItem.ItemID)

		if existItem == nil {
			return fmt.Errorf("item %d not found", lineItem.ItemID)
		}

		err := store.updateStockInternal(lineItem.ItemID, lineItem.Quantity+existItem.Stock)
		if err != nil {
			return err
		}
	}

	delete(store.Orders, orderId)

	return nil

}

func (store *Store) UpdateStock(id int, stock int) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	return store.updateStockInternal(id, stock)
}

func (store *Store) updateStockInternal(itemID int, stock int) error {

	item := store.GetItemByID(itemID)

	if item == nil {

		return fmt.Errorf("item %d not found", itemID)
	}
	item.Stock = stock

	return nil
}
