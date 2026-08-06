package store

import (
	"bytes"
	"checkout-api/models"
	"context"
	"errors"
	"sync"
	"time"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

type Store struct {
	Items              map[int]*models.Item
	Orders             map[int]*models.Order
	Cart               map[int]*models.Cart
	IdempotencyRecords map[string]*models.IdempotencyRecord
	NextOrderId        int
	mutex              sync.RWMutex
}

// cart timeout

const cartInactivityTimeout = 30 * time.Minute

//added a few new store items and categorized them

func NewStore() *Store {
	store := &Store{
		Items:              make(map[int]*models.Item),
		Orders:             make(map[int]*models.Order),
		Cart:               make(map[int]*models.Cart),
		IdempotencyRecords: make(map[string]*models.IdempotencyRecord),
		NextOrderId:        1,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Business Laptop",
		Category:    "Electronics",
		Price:       120000,
		StockSize:   100,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Gaming Mouse",
		Category:    "Electronics",
		Price:       2500,
		StockSize:   100,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Mechanical Keyboard",
		Category:    "Electronics",
		Price:       8000,
		StockSize:   100,
	}

	store.Items[4] = &models.Item{
		ID:          4,
		Name:        "Fridge",
		Description: "Modern Fridge",
		Category:    "Appliances",
		Price:       2500,
		StockSize:   100,
	}

	store.Items[5] = &models.Item{
		ID:          5,
		Name:        "Fridge",
		Description: "Modern Fridge",
		Category:    "Appliances",
		Price:       2500,
		StockSize:   100,
	}

	store.Items[6] = &models.Item{
		ID:          6,
		Name:        "Smartphone",
		Description: "Flagship Smartphone",
		Category:    "Electronics",
		Price:       850000,
		StockSize:   45,
	}
	store.Items[7] = &models.Item{
		ID:          7,
		Name:        "Headphones",
		Description: "Noise-Cancelling Headphones",
		Category:    "Electronics",
		Price:       150000,
		StockSize:   80,
	}
	store.Items[8] = &models.Item{
		ID:          8,
		Name:        "Monitor",
		Description: "Ultra HD Monitor",
		Category:    "Electronics",
		Price:       220000,
		StockSize:   60,
	}
	store.Items[9] = &models.Item{
		ID:          9,
		Name:        "Blender",
		Description: "Power Blender",
		Category:    "Appliances",
		Price:       35000,
		StockSize:   40,
	}
	store.Items[10] = &models.Item{
		ID:          10,
		Name:        "Coffee Maker",
		Description: "Programmable Coffee Maker",
		Category:    "Appliances",
		Price:       60000,
		StockSize:   35,
	}
	store.Items[11] = &models.Item{
		ID:          11,
		Name:        "Microwave",
		Description: "Compact Microwave Oven",
		Category:    "Appliances",
		Price:       100000,
		StockSize:   25,
	}
	store.Items[12] = &models.Item{
		ID:          12,
		Name:        "Sofa",
		Description: "Comfort Sofa",
		Category:    "Furniture",
		Price:       400000,
		StockSize:   15,
	}
	store.Items[13] = &models.Item{
		ID:          13,
		Name:        "Chair",
		Description: "Ergonomic Office Chair",
		Category:    "Furniture",
		Price:       120000,
		StockSize:   50,
	}
	store.Items[14] = &models.Item{
		ID:          14,
		Name:        "Desk",
		Description: "Work Desk",
		Category:    "Furniture",
		Price:       180000,
		StockSize:   30,
	}
	store.Items[15] = &models.Item{
		ID:          15,
		Name:        "Lamp",
		Description: "Modern Desk Lamp",
		Category:    "Home",
		Price:       50000,
		StockSize:   70,
	}

	return store
}

func (store *Store) GetItem(id int) *models.Item {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	if item, ok := store.Items[id]; ok {
		return item
	}
	return nil
}

func (store *Store) CreateItem(item *models.Item) {
	if item == nil {
		return
	}
	store.mutex.Lock()
	defer store.mutex.Unlock()

	store.Items[item.ID] = item
}

func (store *Store) GetItems(ctx context.Context) ([]*models.Item, error) {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		items = append(items, item)
	}
	return items, nil
}

func (store *Store) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     status,
	}

	store.Orders[order.ID] = order
	store.NextOrderId++
	return order
}

func (store *Store) GetOrdersByUserID(userID int) []*models.Order {
	store.mutex.RLock()
	defer store.mutex.RUnlock()

	orders := make([]*models.Order, 0)
	for _, order := range store.Orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}
	return orders
}

func (store *Store) CreateUserCart(cart *models.Cart) {
	if cart == nil {
		return
	}
	store.mutex.Lock()
	defer store.mutex.Unlock()

	currentTime := time.Now()
	if cart.UpdatedAt.IsZero() {
		cart.UpdatedAt = currentTime
	}

	existingCart, isCartFound := store.Cart[cart.UserID]
	if !isCartFound || store.isCartExpired(existingCart, currentTime) {
		store.Cart[cart.UserID] = cart
		return
	}

	// if cart already exists, add or update items in existing cart
	for _, newItem := range cart.Items {
		isItemFoundInCart := false
		for index := 0; index < len(existingCart.Items); index++ {
			if existingCart.Items[index].ItemID == newItem.ItemID {
				existingCart.Items[index].Quantity += newItem.Quantity
				storeItem := store.Items[newItem.ItemID]
				if storeItem != nil {
					existingCart.Items[index].Price = storeItem.Price * existingCart.Items[index].Quantity
				}
				isItemFoundInCart = true
				break
			}
		}

		if !isItemFoundInCart {
			existingCart.Items = append(existingCart.Items, newItem)
		}
	}

	existingCart.UpdatedAt = currentTime
}

func (store *Store) GetUserCart(userID int) *models.Cart {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	if cart, ok := store.Cart[userID]; ok {
		if store.isCartExpired(cart, time.Now()) {
			// carts reset after 30 minutes without activity
			delete(store.Cart, userID)
			return nil
		}
		return cart
	}
	return nil
}

func (store *Store) UpdateCartItemQuantity(userID int, itemID int, quantity int) (*models.Cart, error) {
	store.mutex.Lock() // still haven't fully understood how this works
	defer store.mutex.Unlock()

	userCart, isCartFound := store.Cart[userID]
	if !isCartFound {
		return nil, errors.New("cart not found for this user id")
	}
	if store.isCartExpired(userCart, time.Now()) {
		// expired cart behaves the same as a missing cart,
		delete(store.Cart, userID)
		return nil, errors.New("cart not found for this user id")
	}

	// if quantity is 0, remove item from cart
	if quantity == 0 {
		filteredItems := make([]models.LineItem, 0, len(userCart.Items))
		isItemFoundInCart := false

		for index := 0; index < len(userCart.Items); index++ {
			currentItem := userCart.Items[index]
			if currentItem.ItemID == itemID {
				isItemFoundInCart = true
				continue
			}
			filteredItems = append(filteredItems, currentItem)
		}

		if !isItemFoundInCart {
			return nil, errors.New("item not found in user cart")
		}

		userCart.Items = filteredItems

		// if last item in the cart is removed, delete the cart
		if len(userCart.Items) == 0 {
			delete(store.Cart, userID)
			return &models.Cart{
				ID:     userID,
				UserID: userID,
				Items:  []models.LineItem{},
			}, nil
		}

		userCart.UpdatedAt = time.Now()
		return userCart, nil
	}

	isItemFoundInCart := false
	for index := 0; index < len(userCart.Items); index++ {
		if userCart.Items[index].ItemID == itemID {
			userCart.Items[index].Quantity = quantity
			storeItem := store.Items[itemID]
			if storeItem != nil {
				userCart.Items[index].Price = storeItem.Price * quantity
			}
			isItemFoundInCart = true
			break
		}
	}

	if !isItemFoundInCart {
		storeItem := store.Items[itemID]
		if storeItem == nil {
			return nil, errors.New("item not found in store")
		}
		newLineItem := models.LineItem{
			ItemID:   itemID,
			Quantity: quantity,
			Price:    storeItem.Price * quantity,
		}
		userCart.Items = append(userCart.Items, newLineItem)
	}

	userCart.UpdatedAt = time.Now()
	return userCart, nil
}

// removes an item from the cart, returns boolean
func (store *Store) DeleteCartItem(userID int, itemID int) (*models.Cart, bool, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock() //starting to understand how this works, first locks then unlocks after return

	userCart, isCartFound := store.Cart[userID]
	if !isCartFound {
		return nil, false, errors.New("cart not found for this user id")
	}
	if store.isCartExpired(userCart, time.Now()) {
		// expired cart behaves the same as a missing cart
		delete(store.Cart, userID)
		return nil, false, errors.New("cart not found for this user id")
	}

	filteredItems := make([]models.LineItem, 0, len(userCart.Items))
	isItemFoundInCart := false

	for index := 0; index < len(userCart.Items); index++ {
		currentItem := userCart.Items[index]
		if currentItem.ItemID == itemID {
			isItemFoundInCart = true
			continue
		}
		filteredItems = append(filteredItems, currentItem)
	}

	if !isItemFoundInCart {
		return nil, false, errors.New("item not found in user's cart")
	}

	userCart.Items = filteredItems

	// if last item in the cart is removed, delete the cart
	if len(userCart.Items) == 0 {
		delete(store.Cart, userID)
		return nil, true, nil
	}

	userCart.UpdatedAt = time.Now()
	return userCart, false, nil
}

// deletes the whole cart

func (store *Store) DeleteUserCart(userID int) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	delete(store.Cart, userID)
}

// Idempotency helpers

func (store *Store) ReserveIdempotencyRecord(key string, requestBody []byte, idempotencyCacheDuration time.Duration) (*models.IdempotencyRecord, string) {
	store.mutex.Lock()
	defer store.mutex.Unlock()

	currentTime := time.Now()
	if record, exists := store.IdempotencyRecords[key]; exists {
		if currentTime.Sub(record.CreatedAt) < idempotencyCacheDuration {
			if !bytes.Equal(record.RequestBody, requestBody) {
				return record, models.IdempotencyConflict
			}
			if record.Completed {
				// same key and same body returns the cached response for 24h as expected
				return record, models.IdempotencyCached
			}
			// same request is already running, so wait instead of charging twice like before
			return record, models.IdempotencyProcessing
		}
		delete(store.IdempotencyRecords, key)
	}

	record := &models.IdempotencyRecord{
		Key:         key,
		RequestBody: append([]byte(nil), requestBody...),
		CreatedAt:   currentTime,
		Finished:    make(chan struct{}),
	}
	store.IdempotencyRecords[key] = record
	return record, models.IdempotencyReserved
}

// completes the idempotency record

func (store *Store) CompleteIdempotencyRecord(record *models.IdempotencyRecord, statusCode int, contentType string, responseBody []byte) {
	if record == nil {
		return
	}
	store.mutex.Lock()
	defer store.mutex.Unlock()

	record.StatusCode = statusCode
	record.ContentType = contentType
	record.ResponseBody = append([]byte(nil), responseBody...)
	if !record.Completed {
		record.Completed = true
		close(record.Finished)
	}
}

// checks if the cart is expired, the ttl is 30 mins
func (store *Store) isCartExpired(cart *models.Cart, currentTime time.Time) bool {
	return cart != nil && !cart.UpdatedAt.IsZero() && currentTime.Sub(cart.UpdatedAt) > cartInactivityTimeout
}

func (store *Store) CreateUser(ctx context.Context, username string, passwordHash string) (*models.User, error) {
	return &models.User{
		ID:        1,
		Username:  username,
		CreatedAt: time.Now(),
	}, nil
}

func (store *Store) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	return nil, errors.New("not implemented in memory store")
}

func (store *Store) CreateRefreshToken(ctx context.Context, token *models.RefreshToken) error {
	return errors.New("not implemented in memory store")
}

func (store *Store) GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	return nil, errors.New("not implemented in memory store")
}

func (store *Store) RevokeRefreshToken(ctx context.Context, token string) error {
	return errors.New("not implemented in memory store")
}

