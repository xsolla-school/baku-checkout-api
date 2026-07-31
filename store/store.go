package store

import (
	"checkout-api/models"
	"sync"
	"time"
)

const cartTTL = 30 * time.Minute      //sebetin deaktiv olma muddeti
const idempotencyTTL = 24 * time.Hour //idempotency notlarinin silinme muddeti

type Store struct {
	Items       map[int]*models.Item                 // butun itemler
	Orders      map[int]*models.Order                // orderler
	NextOrderId int                                  //novbeti order
	Carts       map[int]*models.Cart                 //sebet
	Idempotency map[string]*models.IdempotencyRecord //idm keyleri
	mu          sync.Mutex                           // eyni anda iki user emeliyat edirse - digeri ucun kilidleyir
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		NextOrderId: 1,
		Carts:       make(map[int]*models.Cart),
		Idempotency: make(map[string]*models.IdempotencyRecord),
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Laptop",
		Price:       120000,
		StockSize:   100,
		Category:    "electronics",
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Price:       2500,
		StockSize:   100,
		Category:    "electronics",
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Price:       8000,
		StockSize:   100,
		Category:    "electronics",
	}
	store.Items[4] = &models.Item{
		ID:          4,
		Name:        "Desk",
		Description: "Standing desk",
		Price:       45000,
		StockSize:   30,
		Category:    "furniture",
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

func (store *Store) CreateOrder(userID int,
	items []models.LineItem,
	total int,
	status string) *models.Order {

	id := store.NextOrderId
	store.NextOrderId++

	order := &models.Order{
		ID:         id,
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     status,
	}
	store.Orders[id] = order
	return order
}

func (store *Store) GetOrdersByUserId(userID int) []*models.Order {
	orders := make([]*models.Order, 0)
	for _, order := range store.Orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}
	return orders
}

// cart is expired or not
func ageCart(cart *models.Cart) {
	if cart != nil && !cart.UpdatedAt.IsZero() && time.Since(cart.UpdatedAt) > cartTTL {
		cart.Items = []models.CartItem{}
		cart.UpdatedAt = time.Now()
	}
}

func (store *Store) GetCart(userID int) *models.Cart {
	store.mu.Lock()
	defer store.mu.Unlock()

	cart, ok := store.Carts[userID]
	if !ok {
		return nil
	}
	ageCart(cart)
	return cart
}

// userin sebetine mehsul elave etmek/ movcud mehsulun quantity update
func (store *Store) UpsertCartItem(userID, itemID, quantity int) *models.Cart {
	store.mu.Lock()
	defer store.mu.Unlock()

	cart, ok := store.Carts[userID]
	if !ok {
		cart = &models.Cart{UserID: userID, Items: []models.CartItem{}}
		store.Carts[userID] = cart
	}
	ageCart(cart)

	found := false
	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items[i].Quantity = quantity
			found = true
			break
		}
	}
	if !found {
		cart.Items = append(cart.Items, models.CartItem{ItemID: itemID, Quantity: quantity})
	}
	cart.UpdatedAt = time.Now()
	return cart
}

func (store *Store) RemoveCartItem(userID, itemID int) (cart *models.Cart, deleted bool, found bool) {
	store.mu.Lock()
	defer store.mu.Unlock()

	c, ok := store.Carts[userID]
	if !ok {
		return nil, false, false
	}
	ageCart(c)

	idx := -1
	for i := range c.Items {
		if c.Items[i].ItemID == itemID {
			idx = i
			break
		}
	}
	if idx == -1 {
		return c, false, false
	}

	c.Items = append(c.Items[:idx], c.Items[idx+1:]...)

	// Task 2: last item removed -> the whole cart is deleted.
	if len(c.Items) == 0 {
		delete(store.Carts, userID)
		return nil, true, true
	}

	c.UpdatedAt = time.Now()
	return c, false, true
}

func (store *Store) DeleteCart(userID int) {
	store.mu.Lock()
	defer store.mu.Unlock()
	delete(store.Carts, userID)
}

func (store *Store) GetIdempotencyRecord(key string) *models.IdempotencyRecord {
	store.mu.Lock()
	defer store.mu.Unlock()

	rec, ok := store.Idempotency[key]
	if !ok {
		return nil
	}
	if time.Since(rec.CreatedAt) > idempotencyTTL {
		delete(store.Idempotency, key)
		return nil
	}
	return rec
}

func (store *Store) SaveIdempotencyRecord(key, requestHash string, statusCode int, body []byte) {
	store.mu.Lock()
	defer store.mu.Unlock()

	store.Idempotency[key] = &models.IdempotencyRecord{
		Key:          key,
		RequestHash:  requestHash,
		StatusCode:   statusCode,
		ResponseBody: body,
		CreatedAt:    time.Now(),
	}
}
