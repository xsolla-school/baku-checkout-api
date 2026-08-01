package store

import (
	"checkout-api/models"
	"time"
)

const cartTTL = 30 * time.Minute

type Store struct {
	Items       map[int]*models.Item
	Order       map[int]*models.Order
	NextOrderId int
	Carts       map[int]*models.Cart
	NextCartId  int
	idemKey     map[string]*models.PaymentResponse
	PaymentId   int
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Order:       make(map[int]*models.Order),
		NextOrderId: 1,
		Carts:       make(map[int]*models.Cart),
		NextCartId:  1,
		idemKey:     make(map[string]*models.PaymentResponse),
		PaymentId:   1,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Laptop",
		Price:       120000,
		Stock:       100,
	}

	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Price:       2500,
		Stock:       100,
	}

	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Price:       8000,
		Stock:       100,
	}

	return store
}

func (store *Store) GetItems() []*models.Item {
	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		items = append(items, item)
	}
	return items
}

func (store *Store) GetItem(id int) *models.Item {
	return store.Items[id]
}

func (store *Store) CreateOrder(userId int, items []models.LineItem, total int, status string) *models.Order {
	order := &models.Order{
		ID:     store.NextOrderId,
		UserId: userId,
		Items:  items,
		Total:  total,
		Status: status,
	}
	store.Order[order.ID] = order
	store.NextOrderId++
	return order
}

func (store *Store) UserOrderHistory(userId int) []*models.Order {
	orders := make([]*models.Order, 0, len(store.Order))
	for _, order := range store.Order {
		if userId == order.UserId {
			orders = append(orders, order)
		}
	}
	return orders
}

func (store *Store) CreateUserCart(req *models.CreateCartRequest) *models.Cart {
	cart := &models.Cart{
		ID:        store.NextCartId,
		UserId:    req.UserId,
		LineItems: req.Items,
		ExpiresAt: time.Now().Add(cartTTL),
	}
	store.NextCartId++
	store.Carts[cart.UserId] = cart
	return cart
}

func (store *Store) GetUserCart(userId int) *models.Cart {
	return store.getActiveCart(userId)
}

func (store *Store) UpdateItemQuantity(itemId int, req *models.UpdateItemQuantity) (*models.Cart, bool) {
	cart := store.getActiveCart(itemId)
	if cart == nil {
		return nil, true
	}

	flag := false
	for i, lineItem := range cart.LineItems {
		if lineItem.ItemID == itemId {
			lineItem.Quantity = req.Quantity
			cart.LineItems[i] = lineItem
			flag = true
		}
	}
	if !flag {
		return cart, flag
	}
	return cart, true
}

func (store *Store) DeleteItemFromCart(itemId int, req *models.DeleteItemFromCart) (*models.Cart, bool) {
	cart := store.getActiveCart(req.UserId)
	if cart == nil {
		return nil, true
	}

	updatedItems := make([]models.LineItem, 0, len(cart.LineItems))

	flag := false
	for _, item := range cart.LineItems {
		if item.ItemID == itemId {
			flag = true
			continue
		}
		updatedItems = append(updatedItems, item)
	}

	if !flag {
		return cart, flag
	}

	if len(updatedItems) == 0 {
		delete(store.Carts, req.UserId)
	}

	cart.LineItems = updatedItems
	return cart, flag
}

func (store *Store) IKeyExists(idempotentKey string, requestHash string) (*models.PaymentResponse, bool, bool) {
	now := time.Now()
	response, exists := store.idemKey[idempotentKey]

	if exists {
		if !now.Before(response.ExpiresAt) {
			delete(store.idemKey, idempotentKey)
		} else {
			if response.RequiresHash != requestHash {
				return response, true, true
			}
			return response, true, false
		}
	}

	newResponse := &models.PaymentResponse{
		PaymentId:    store.PaymentId,
		Status:       "",
		UserId:       0,
		ExpiresAt:    time.Now().Add(24 * time.Hour),
		RequiresHash: requestHash,
	}
	store.PaymentId++
	store.idemKey[idempotentKey] = newResponse
	return newResponse, false, false

}

func (store *Store) DeleteIKey(idempotentKey string) {
	delete(store.idemKey, idempotentKey)
}

func (store *Store) getActiveCart(userID int) *models.Cart {
	cart := store.Carts[userID]
	if cart == nil {
		return nil
	}
	now := time.Now()
	if !now.Before(cart.ExpiresAt) {
		delete(store.Carts, userID)
		return nil
	}
	cart.ExpiresAt = now.Add(cartTTL)
	return cart
}
