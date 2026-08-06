package store

//
//import "checkout-api/models"
//
//// Implement in-memory Store with NewStore() constructor.
//// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
//// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)
//
//type Store struct {
//	Items            map[int]*models.Item
//	Orders           map[int]*models.Order
//	NextOrderId      int
//	Carts            map[int]*models.Cart
//	IdempotencyStore map[string]*models.IdempotencyRecord
//}
//
//func NewStore() *Store {
//	store := &Store{
//		Items:            make(map[int]*models.Item),
//		Orders:           make(map[int]*models.Order),
//		Carts:            make(map[int]*models.Cart),
//		IdempotencyStore: make(map[string]*models.IdempotencyRecord),
//		NextOrderId:      1,
//	}
//
//	store.Items[1] = &models.Item{
//		ID:          1,
//		Name:        "Laptop",
//		Description: "Laptop",
//		Price:       120000,
//		Stock:   100,
//		Category:    "Electronics",
//	}
//	store.Items[2] = &models.Item{
//		ID:          2,
//		Name:        "Mouse",
//		Description: "Mouse",
//		Price:       2500,
//		Stock:   100,
//		Category:    "Electronics",
//	}
//	store.Items[4] = &models.Item{
//		ID:          4,
//		Name:        "Bread",
//		Description: "Fresh bread",
//		Price:       100,
//		Stock:   200,
//		Category:    "Food",
//	}
//
//	store.Items[5] = &models.Item{
//		ID:          5,
//		Name:        "Milk",
//		Description: "1L Milk",
//		Price:       250,
//		Stock:   150,
//		Category:    "Food",
//	}
//	return store
//}
//
//func (store *Store) GetItems() []*models.Item {
//	items := make([]*models.Item, 0, len(store.Items))
//	for _, item := range store.Items {
//		items = append(items, item)
//	}
//	return items
//}
//func (store *Store) GetItem(id int) *models.Item {
//	for _, item := range store.Items {
//		if item.ID == id {
//			return item
//		}
//	}
//	return nil
//}
//func (store *Store) CreateOrder(userID int,
//	items []models.LineItem,
//	total int,
//	status string) *models.Order {
//	order := &models.Order{
//		ID:         store.NextOrderId,
//		UserID:     userID,
//		Items:      items,
//		TotalPrice: total,
//		Status:     status,
//	}
//	store.Orders[order.ID] = order
//	store.NextOrderId++
//	return order
//}
//
//func (store *Store) GetOrdersByUserId(userId int) []*models.Order {
//	orders := make([]*models.Order, 0, len(store.Orders))
//	for _, order := range store.Orders {
//		if order.UserID == userId {
//			orders = append(orders, order)
//		}
//	}
//	return orders
//}
//
//func (s *Store) CreateUserCart(cart *models.Cart) {
//	s.Carts[cart.UserID] = cart
//}
//
//func (s *Store) GetUserCart(userID int) *models.Cart {
//	if c, ok := s.Carts[userID]; ok {
//		return c
//	}
//	return nil
//}
//func (s *Store) DeleteUserCart(userID int) {
//	delete(s.Carts, userID)
//}
//
//func (s *Store) CreateIdempotencyRecord(key string, record *models.IdempotencyRecord) {
//	s.IdempotencyStore[key] = record
//}
//func (s *Store) DeleteIdempotencyRecord(key string) {
//	delete(s.IdempotencyStore, key)
//}
//func (s *Store) GetIdempotencyRecord(key string) *models.IdempotencyRecord {
//	if c, ok := s.IdempotencyStore[key]; ok {
//		return c
//	}
//	return nil
//}
