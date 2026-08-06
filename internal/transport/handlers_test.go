package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"checkout-api/internal/models"
)

// =========================================================================
// MOCK STORE (Satisfies ItemStore, service.OrderStore, service.CartStore)
// =========================================================================

type MockStore struct {
	items         []*models.Item
	cart          *models.Cart
	idempotencyOk bool
}

func (m *MockStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	return m.items, nil
}
func (m *MockStore) GetItem(ctx context.Context, id int) *models.Item {
	for _, item := range m.items {
		if item.ID == id {
			return item
		}
	}
	return nil
}
func (m *MockStore) GetOrdersByUserID(ctx context.Context, userID int) []*models.Order {
	return []*models.Order{}
}
func (m *MockStore) GetUserCart(ctx context.Context, userID int) *models.Cart {
	return m.cart
}
func (m *MockStore) UpdateCartItemQuantity(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, error) {
	return m.cart, nil
}
func (m *MockStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	return true, nil
}
func (m *MockStore) GetIdempotencyRecord(ctx context.Context, key string) *models.IdempotencyRecord {
	return nil
}
func (m *MockStore) SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) {
}
func (m *MockStore) ReserveIdempotencyKey(ctx context.Context, key string) bool {
	return m.idempotencyOk
}
func (m *MockStore) CreateUser(ctx context.Context, email, password string) error { return nil }
func (m *MockStore) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return nil, nil
}
func (m *MockStore) SaveRefreshToken(ctx context.Context, userID int, token string, expiresAt time.Time) error {
	return nil
}
func (m *MockStore) GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	return nil, nil
}
func (m *MockStore) RevokeRefreshToken(ctx context.Context, token string) error { return nil }

// Service Store Methods
func (m *MockStore) GetItemsByIDs(ctx context.Context, ids []int) ([]*models.Item, error) {
	return m.items, nil
}
func (m *MockStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) *models.Order {
	return &models.Order{ID: 1, UserID: userID, Status: status}
}
func (m *MockStore) DeleteCart(ctx context.Context, userID int)            {}
func (m *MockStore) CreateUserCart(ctx context.Context, cart *models.Cart) {}

// =========================================================================
// HELPER FUNCTIONS
// =========================================================================

// injectUserContext simulates what the WithAuth middleware does for protected routes.
func injectUserContext(r *http.Request, userID int) *http.Request {
	ctx := context.WithValue(r.Context(), userIDKey, userID)
	return r.WithContext(ctx)
}

func setupTestEnvironment() (*Handler, *MockStore) {
	SigningSecret = "test-secret"
	mockDB := &MockStore{
		items: []*models.Item{
			{ID: 1, Name: "Laptop", Price: 120000, Stock: 10},
		},
		idempotencyOk: true, // Default to true so CreateOrder tests pass
	}

	orderSvc := service.NewOrderService(mockDB)
	cartSvc := service.NewCartService(mockDB)
	h := NewHandler(mockDB, orderSvc, cartSvc)

	return h, mockDB
}

// =========================================================================
// TESTS
// =========================================================================

func TestGetItems(t *testing.T) {
	h, _ := setupTestEnvironment()

	req := httptest.NewRequest(http.MethodGet, "/items", nil)
	w := httptest.NewRecorder()

	h.GetItems(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Laptop") {
		t.Errorf("expected body to contain Laptop, got: %s", w.Body.String())
	}
}

func TestGetItemByID(t *testing.T) {
	h, _ := setupTestEnvironment()

	// Valid Request
	req := httptest.NewRequest(http.MethodGet, "/items/1", nil)
	req.SetPathValue("id", "1") // Simulate standard library routing variable
	w := httptest.NewRecorder()
	h.GetItemByID(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200 for valid ID, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Laptop") {
		t.Errorf("expected body to contain Laptop")
	}

	// Not Found Request
	reqNotFound := httptest.NewRequest(http.MethodGet, "/items/99", nil)
	reqNotFound.SetPathValue("id", "99")
	wNotFound := httptest.NewRecorder()
	h.GetItemByID(wNotFound, reqNotFound)

	if wNotFound.Code != http.StatusNotFound {
		t.Errorf("expected status 404 for missing ID, got %d", wNotFound.Code)
	}
}

func TestGetUserCart(t *testing.T) {
	h, mockDB := setupTestEnvironment()

	// Scenario 1: Empty Cart (No cart exists in DB)
	reqEmpty := httptest.NewRequest(http.MethodGet, "/user/cart", nil)
	reqEmpty = injectUserContext(reqEmpty, 1) // Securely inject userID = 1
	wEmpty := httptest.NewRecorder()

	h.GetUserCart(wEmpty, reqEmpty)

	if wEmpty.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", wEmpty.Code)
	}
	if !strings.Contains(wEmpty.Body.String(), `"items":[]`) {
		t.Errorf("expected empty items array, got %s", wEmpty.Body.String())
	}

	// Scenario 2: Populated Cart
	mockDB.cart = &models.Cart{
		UserID: 1,
		Items:  []models.LineItem{{ItemID: 1, Quantity: 2, Price: 120000}},
	}

	reqFull := httptest.NewRequest(http.MethodGet, "/user/cart", nil)
	reqFull = injectUserContext(reqFull, 1)
	wFull := httptest.NewRecorder()

	h.GetUserCart(wFull, reqFull)

	if !strings.Contains(wFull.Body.String(), `"quantity":2`) {
		t.Errorf("expected populated cart body, got %s", wFull.Body.String())
	}
}

func TestCreateOrder(t *testing.T) {
	h, _ := setupTestEnvironment()

	body := CreateOrderRequest{
		LineItems: []LineItemRequest{{ItemID: 1, Quantity: 1}},
	}
	bodyBytes, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(bodyBytes))
	req.Header.Set("Idempotency-Key", "test-key-123") // Required by handler
	req = injectUserContext(req, 1)                   // Securely inject userID = 1

	w := httptest.NewRecorder()
	h.CreateOrder(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("expected status 201 Created, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"status":"paid"`) {
		t.Errorf("expected paid status, got %s", w.Body.String())
	}
}
