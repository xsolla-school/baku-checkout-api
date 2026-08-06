package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"checkout-api/models"

	"github.com/jackc/pgx/v5"
)

// PostgresStore - verilənlər bazası ilə işləyən məhsul və sifariş saxlancı.
type PostgresStore struct {
	dbConn *pgx.Conn
}

// NewPostgresStore yeni Postgres saxlancı yaradır.
func NewPostgresStore(dbConn *pgx.Conn) *PostgresStore {
	return &PostgresStore{
		dbConn: dbConn,
	}
}

func (s *PostgresStore) DB() *Query {
	return &Query{
		DBTX: s.dbConn,
	}
}

func (s *PostgresStore) WithTx(transaction pgx.Tx) *Query {
	return &Query{
		DBTX: transaction,
	}
}

func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	queryRows, err := s.DB().GetItems(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to select all items", err)
	}
	defer queryRows.Close()

	var itemList []*models.Item
	for queryRows.Next() {
		var currentItem models.Item
		err := queryRows.Scan(
			&currentItem.ID,
			&currentItem.Name,
			&currentItem.Description,
			&currentItem.Price,
			&currentItem.Stock,
			&currentItem.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("unable to scan row: %w", err)
		}
		itemList = append(itemList, &currentItem)
	}

	if queryRows.Err() != nil {
		return nil, queryRows.Err()
	}

	return itemList, nil
}

func (s *PostgresStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	var targetItem models.Item
	err := s.DB().GetItemByID(ctx, id).Scan(
		&targetItem.ID,
		&targetItem.Name,
		&targetItem.Description,
		&targetItem.Price,
		&targetItem.Stock,
		&targetItem.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &targetItem, nil
}

func (s *PostgresStore) RotateRefreshToken(
	ctx context.Context,
	oldTokenHash []byte,
	newTokenHash []byte,
	newExpiresAt time.Time,
) (int, error) {
	activeTx, err := s.dbConn.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("failed to begin refresh-token transaction: %w", err)
	}
	defer activeTx.Rollback(ctx)

	transactionQuery := s.WithTx(activeTx)
	var currentUserID int
	var oldExpiryTime time.Time

	err = transactionQuery.GetActiveRefreshTokenForUpdate(ctx, oldTokenHash).Scan(
		&currentUserID,
		&oldExpiryTime,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("invalid or inactive refresh token")
		}
		return 0, fmt.Errorf("failed to retrieve refresh token: %w", err)
	}

	if time.Now().After(oldExpiryTime) {
		return 0, fmt.Errorf("refresh token has expired")
	}

	cmdTag, err := transactionQuery.DeactivateRefreshToken(ctx, oldTokenHash)
	if err != nil {
		return 0, fmt.Errorf("failed to deactivate refresh token: %w", err)
	}
	if cmdTag.RowsAffected() != 1 {
		return 0, fmt.Errorf("failed to deactivate refresh token")
	}

	if _, err := transactionQuery.InsertRefreshToken(ctx, currentUserID, newTokenHash, newExpiresAt); err != nil {
		return 0, fmt.Errorf("failed to save new refresh token: %w", err)
	}

	if err := activeTx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("failed to commit refresh-token rotation: %w", err)
	}

	return currentUserID, nil
}

func (s *PostgresStore) CreateOrder(
	ctx context.Context,
	userID int,
	items []models.LineItem,
	total int,
	status string,
) (*models.Order, error) {
	orderTx, err := s.dbConn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer orderTx.Rollback(ctx)

	txQuery := s.WithTx(orderTx)

	for _, lineItem := range items {
		var dbItem models.Item
		err := txQuery.GetItemByIDForUpdate(ctx, lineItem.ItemID).Scan(
			&dbItem.ID,
			&dbItem.Name,
			&dbItem.Description,
			&dbItem.Price,
			&dbItem.Stock,
			&dbItem.CreatedAt,
		)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("item %d not found", lineItem.ItemID)
			}
			return nil, fmt.Errorf("failed to lock item %d: %w", lineItem.ItemID, err)
		}
		if dbItem.Stock < lineItem.Quantity {
			return nil, fmt.Errorf("insufficient stock for item %d: have %d, need %d", lineItem.ItemID, dbItem.Stock, lineItem.Quantity)
		}
	}

	var newOrderID int
	if err := txQuery.InsertOrderReturning(ctx, userID, total, status).Scan(&newOrderID); err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}

	for _, lineItem := range items {
		if _, err := txQuery.InsertLineItem(ctx, newOrderID, lineItem.ItemID, lineItem.Price, lineItem.Quantity); err != nil {
			return nil, fmt.Errorf("failed to insert line item for item %d: %w", lineItem.ItemID, err)
		}
		if _, err := txQuery.DecrementItemStock(ctx, lineItem.ItemID, lineItem.Quantity); err != nil {
			return nil, fmt.Errorf("failed to decrement stock for item %d: %w", lineItem.ItemID, err)
		}
	}

	if err := orderTx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &models.Order{
		ID:     newOrderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}, nil
}

func (s *PostgresStore) UpdateOrderStatus(ctx context.Context, orderID int, status string) error {
	_, err := s.DB().UpdateOrderStatus(ctx, orderID, status)
	return err
}

func (s *PostgresStore) UpsertCartItem(ctx context.Context, userID int, itemID int, quantity int) error {
	_, err := s.DB().UpsertCart(ctx, userID, itemID, quantity)
	return err
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) ([]models.CartItem, error) {
	cartRows, err := s.DB().GetItemsFromUserCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart for user %d: %w", userID, err)
	}
	defer cartRows.Close()

	var cartItemsList []models.CartItem
	for cartRows.Next() {
		var cartElem models.CartItem
		if err := cartRows.Scan(
			&cartElem.ID,
			&cartElem.Name,
			&cartElem.Description,
			&cartElem.Price,
			&cartElem.Stock,
			&cartElem.CreatedAt,
			&cartElem.Quantity,
		); err != nil {
			return nil, fmt.Errorf("failed to scan cart row: %w", err)
		}
		cartItemsList = append(cartItemsList, cartElem)
	}

	if cartRows.Err() != nil {
		return nil, cartRows.Err()
	}

	return cartItemsList, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	_, err := s.DB().DeleteCartByUserID(ctx, userID)
	return err
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) error {
	_, err := s.DB().DeleteItemFromUserCart(ctx, userID, itemID)
	return err
}

func (s *PostgresStore) FindUserByEmail(ctx context.Context, email string) (models.User, error) {
	var appUser models.User
	queryRow := s.DB().GetUserByEmail(ctx, email)
	err := queryRow.Scan(&appUser.ID, &appUser.Email, &appUser.Hash)
	if err != nil {
		return models.User{}, err
	}
	return appUser, nil
}

func (s *PostgresStore) SaveUser(ctx context.Context, email string, hash []byte) error {
	_, err := s.DB().InsertUser(ctx, email, hash)
	return err
}

func (s *PostgresStore) SaveRefreshToken(
	ctx context.Context,
	userID int,
	tokenHash []byte,
	expiresAt time.Time,
) error {
	_, err := s.DB().InsertRefreshToken(ctx, userID, tokenHash, expiresAt)
	if err != nil {
		return fmt.Errorf("failed to save refresh token: %w", err)
	}
	return nil
}
