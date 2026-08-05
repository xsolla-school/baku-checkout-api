package postgres

import (
	"checkout-api/internal/models"
	"context"
	"errors"
	"fmt"
	"time"
	
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)


const CartTTL = 30 * time.Minute

type CartRepository struct {
	db *pgxpool.Pool
}

func NewCartRepository(db *pgxpool.Pool) *CartRepository {
	return &CartRepository{db: db}
}

func (r *CartRepository) GetOrCreateCart(ctx context.Context, tx pgx.Tx, userID int) (string, error) {
	var cartID string
	var updatedAt time.Time
	
	err := tx.QueryRow(ctx, `SELECT id, updated_at FROM carts WHERE user_id = $1`, userID).Scan(&cartID, &updatedAt)
	if err == nil {
		if CartTTL > 0 && time.Since(updatedAt) > CartTTL {
			if _, delErr := tx.Exec(ctx, `DELETE FROM carts WHERE id = $1`, cartID); delErr != nil {
				return "", fmt.Errorf("postgres: delete expired cart: %w", delErr)
			}
			err = pgx.ErrNoRows
		}
	}
	
	if errors.Is(err, pgx.ErrNoRows) {
		if err := tx.QueryRow(ctx, `INSERT INTO carts (user_id) VALUES ($1) RETURNING id`, userID).Scan(&cartID); err != nil {
			return "", fmt.Errorf("postgres: create cart: %w", err)
		}
		return cartID, nil
	}
	if err != nil {
		return "", fmt.Errorf("postgres: query cart: %w", err)
	}
	return cartID, nil
}

func (r *CartRepository) GetCartByID(ctx context.Context, tx pgx.Tx, cartID string) (*models.Cart, error) {
	cart := &models.Cart{ID: cartID, Items: []models.LineItem{}}
	
	const query = `
		SELECT c.user_id, c.updated_at, ci.item_id, ci.quantity
		FROM carts c
		LEFT JOIN cart_items ci ON ci.cart_id = c.id
		WHERE c.id = $1`
	
	rows, err := tx.Query(ctx, query, cartID)
	if err != nil {
		return nil, fmt.Errorf("postgres: load cart: %w", err)
	}
	defer rows.Close()
	
	for rows.Next() {
		var userID int
		var updatedAt time.Time
		var itemID *string
		var qty *int
		if err := rows.Scan(&userID, &updatedAt, &itemID, &qty); err != nil {
			return nil, fmt.Errorf("postgres: scan cart line: %w", err)
		}
		cart.UserID = userID
		cart.UpdatedAt = updatedAt
		if itemID != nil {
			cart.Items = append(cart.Items, models.LineItem{ItemID: *itemID, Quantity: *qty})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate cart rows: %w", err)
	}
	
	return cart, nil
}

func (r *CartRepository) GetByUserID(ctx context.Context, userID int) (*models.Cart, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)
	
	cartID, err := r.GetOrCreateCart(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	cart, err := r.GetCartByID(ctx, tx, cartID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres: commit tx: %w", err)
	}
	return cart, nil
}

func (r *CartRepository) AddOrUpdateItem(ctx context.Context, userID int, itemID string, quantity int) (*models.Cart, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)
	
	var stock int
	err = tx.QueryRow(ctx, `SELECT stock FROM items WHERE id = $1 FOR UPDATE`, itemID).Scan(&stock)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: lock item stock: %w", err)
	}
	
	cartID, err := r.GetOrCreateCart(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	
	var currentQty int
	err = tx.QueryRow(ctx, `SELECT quantity FROM cart_items WHERE cart_id = $1 AND item_id = $2`, cartID, itemID).Scan(&currentQty)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("postgres: check existing cart item: %w", err)
	}
	
	if currentQty+quantity > stock {
		return nil, ErrInsufficientStock
	}
	
	const upsert = `
		INSERT INTO cart_items (cart_id, item_id, quantity) VALUES ($1, $2, $3)
		ON CONFLICT (cart_id, item_id) DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity`
	if _, err := tx.Exec(ctx, upsert, cartID, itemID, quantity); err != nil {
		return nil, fmt.Errorf("postgres: upsert cart item: %w", err)
	}
	
	if _, err := tx.Exec(ctx, `UPDATE carts SET updated_at = now() WHERE id = $1`, cartID); err != nil {
		return nil, fmt.Errorf("postgres: touch cart updated_at: %w", err)
	}
	
	cart, err := r.GetCartByID(ctx, tx, cartID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres: commit tx: %w", err)
	}
	return cart, nil
}

func (r *CartRepository) RemoveItem(ctx context.Context, userID int, itemID string) (*models.Cart, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)
	
	cartID, err := r.GetOrCreateCart(ctx, tx, userID)
	if err != nil {
		return nil, err
	}
	
	tag, err := tx.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1 AND item_id = $2`, cartID, itemID)
	if err != nil {
		return nil, fmt.Errorf("postgres: delete cart item: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil, ErrItemNotFound
	}
	
	if _, err := tx.Exec(ctx, `UPDATE carts SET updated_at = now() WHERE id = $1`, cartID); err != nil {
		return nil, fmt.Errorf("postgres: touch cart: %w", err)
	}
	
	cart, err := r.GetCartByID(ctx, tx, cartID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres: commit tx: %w", err)
	}
	return cart, nil
}
type UpdateCartItemParams struct {
	UserID   int
	ItemID   string
	Quantity int
}

func (r *CartRepository) UpdateItemQuantity(
	ctx context.Context,
	params UpdateCartItemParams,
) (*models.Cart, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)
	
	cartID, err := r.GetOrCreateCart(ctx, tx, params.UserID)
	if err != nil {
		return nil, err
	}
	
	var stock int
	err = tx.QueryRow(ctx,
		`SELECT stock FROM items WHERE id = $1`,
		params.ItemID,
	).Scan(&stock)
	
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: get item stock: %w", err)
	}
	
	if params.Quantity > stock {
		return nil, ErrInsufficientStock
	}
	
	tag, err := tx.Exec(ctx, `
		UPDATE cart_items
		SET quantity = $1
		WHERE cart_id = $2
		  AND item_id = $3
	`, params.Quantity, cartID, params.ItemID)
	
	if err != nil {
		return nil, fmt.Errorf("postgres: update cart item: %w", err)
	}
	
	if tag.RowsAffected() == 0 {
		return nil, ErrItemNotFound
	}
	
	if _, err := tx.Exec(ctx,
		`UPDATE carts SET updated_at = now() WHERE id = $1`,
		cartID,
	); err != nil {
		return nil, fmt.Errorf("postgres: touch cart: %w", err)
	}
	
	cart, err := r.GetCartByID(ctx, tx, cartID)
	if err != nil {
		return nil, err
	}
	
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres: commit tx: %w", err)
	}
	
	return cart, nil
}


func (r *CartRepository) ClearCart(ctx context.Context, userID int) error {
	if _, err := r.db.Exec(ctx, `DELETE FROM carts WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("postgres: clear cart: %w", err)
	}
	return nil
}
