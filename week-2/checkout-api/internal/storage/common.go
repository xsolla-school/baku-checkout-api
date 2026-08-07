package storage

import (
	"checkout-api/internal/models"
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store interface {
	// Items
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	CreateItem(ctx context.Context, item *models.Item) error
	UpdateItem(ctx context.Context, item *models.Item) error
	DeleteItem(ctx context.Context, id int) error

	// Users
	CreateUser(ctx context.Context, user *models.User) error
	GetUser(ctx context.Context, id int) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, id int) error
	ListUsers(ctx context.Context) ([]*models.User, error)

	// Carts
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	CreateUserCart(ctx context.Context, cart *models.Cart) error
	UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error)
	AddToCart(ctx context.Context, userID int, item models.LineItem) error
	RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error)
	DeleteUserCart(ctx context.Context, userID int) error

	// Orders
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error)
	GetOrderByID(ctx context.Context, id int) (*models.Order, error)
	GetOrdersByUserID(ctx context.Context, userID int) ([]*models.Order, error)
	UpdateOrderStatus(ctx context.Context, id int, status string) error
	DecrementStock(ctx context.Context, itemID int, quantity int) error
}

type PostgresStore struct {
	conn *pgxpool.Pool
}

func NewPostgresStore(conn *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{conn: conn}
}
