package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type DBTX interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

type Query struct {
	DBTX DBTX
}

func NewQuery(dbtx DBTX) *Query {
	return &Query{DBTX: dbtx}
}

func (q *Query) GetItems(ctx context.Context) (pgx.Rows, error) {
	return q.DBTX.Query(ctx, `
		SELECT id, name, description, price, stock, created_at
		FROM items`)
}

func (q *Query) GetItemByID(ctx context.Context, id int) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		SELECT id, name, description, price, stock, created_at
		FROM items
		WHERE id = $1
	`, id)
}

func (q *Query) GetItemForUpdate(ctx context.Context, id int) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		SELECT stock, price
		FROM items
		WHERE id = $1
		FOR UPDATE
	`, id)
}

func (q *Query) DecrementItemStock(ctx context.Context, itemID, quantity int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, `
		UPDATE items
		SET stock = stock - $2
		WHERE id = $1
	`, itemID, quantity)
}

func (q *Query) UpsertCart(ctx context.Context, userID int, ttlSeconds float64) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		INSERT INTO carts (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO UPDATE
		SET last_activity = NOW()
		WHERE carts.last_activity <= NOW() - make_interval(secs => $2)
		RETURNING id, last_activity
	`, userID, ttlSeconds)
}

func (q *Query) TouchCart(ctx context.Context, userID int, ttlSeconds float64) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		UPDATE carts
		SET last_activity = NOW()
		WHERE user_id = $1
		  AND last_activity > NOW() - make_interval(secs => $2)
		RETURNING id, user_id, last_activity
	`, userID, ttlSeconds)
}

func (q *Query) InsertCartItem(ctx context.Context, cartID, itemID, quantity int) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		INSERT INTO cart_items (cart_id, item_id, price, quantity)
		SELECT $1, id, price, $3
		FROM items
		WHERE id = $2
		RETURNING price
	`, cartID, itemID, quantity)
}

func (q *Query) GetCartItems(ctx context.Context, cartID int) (pgx.Rows, error) {
	return q.DBTX.Query(ctx, `
		SELECT item_id, price, quantity
		FROM cart_items
		WHERE cart_id = $1
	`, cartID)
}

func (q *Query) UpdateCartItemQuantity(ctx context.Context, userID, itemID, quantity int, ttlSeconds float64) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		WITH active_cart AS (
			UPDATE carts
			SET last_activity = NOW()
			WHERE user_id = $1
			  AND last_activity > NOW() - make_interval(secs => $4)
			RETURNING id, user_id, last_activity
		)
		UPDATE cart_items ci
		SET quantity = $3
		FROM active_cart ac
		WHERE ci.cart_id = ac.id
		  AND ci.item_id = $2
		RETURNING ac.id, ac.user_id, ac.last_activity
	`, userID, itemID, quantity, ttlSeconds)
}

func (q *Query) DeleteCartItem(ctx context.Context, userID, itemID int, ttlSeconds float64) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		WITH active AS (
			UPDATE carts
			SET last_activity = NOW()
			WHERE user_id = $1
			  AND last_activity > NOW() - make_interval(secs => $3)
			RETURNING id
		)
		DELETE FROM cart_items ci
		USING active a
		WHERE ci.cart_id = a.id
		  AND ci.item_id = $2
		RETURNING ci.cart_id
	`, userID, itemID, ttlSeconds)
}

func (q *Query) ClearCartItems(ctx context.Context, cartID int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, cartID)
}

func (q *Query) DeleteCartIfEmpty(ctx context.Context, cartID int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, `
		DELETE FROM carts c
		WHERE c.id = $1
		  AND NOT EXISTS (SELECT 1 FROM cart_items ci WHERE ci.cart_id = c.id)
	`, cartID)
}

func (q *Query) DeleteCartByUserID(ctx context.Context, userID int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, `DELETE FROM carts WHERE user_id = $1`, userID)
}

// orders

func (q *Query) InsertOrder(ctx context.Context, userID, totalPrice int, status string) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		INSERT INTO orders (user_id, total_price, status)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`, userID, totalPrice, status)
}

func (q *Query) InsertOrderItem(ctx context.Context, orderID, itemID, price, quantity int) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		INSERT INTO order_items (order_id, item_id, price, quantity)
		VALUES ($1, $2, $3, $4)
		RETURNING item_id, price, quantity
	`, orderID, itemID, price, quantity)
}

func (q *Query) GetOrderByID(ctx context.Context, orderID int) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		SELECT id, user_id, total_price, status, created_at
		FROM orders
		WHERE id = $1
	`, orderID)
}

func (q *Query) GetOrdersByUserID(ctx context.Context, userID int) (pgx.Rows, error) {
	return q.DBTX.Query(ctx, `
		SELECT id, user_id, total_price, status, created_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
}

func (q *Query) GetOrderItemsByOrderIDs(ctx context.Context, orderIDs []int) (pgx.Rows, error) {
	return q.DBTX.Query(ctx, `
		SELECT order_id, item_id, price, quantity
		FROM order_items
		WHERE order_id = ANY($1)
	`, orderIDs)
}

func (q *Query) GetIdempotencyKey(ctx context.Context, userID int, key string, ttlSeconds float64) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		SELECT order_id
		FROM idempotency_keys
		WHERE user_id = $1
		  AND key = $2
		  AND created_at > NOW() - make_interval(secs => $3)
	`, userID, key, ttlSeconds)
}

func (q *Query) InsertIdempotencyKey(ctx context.Context, userID int, key string, orderID *int, status string) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, `
		INSERT INTO idempotency_keys (user_id, key, order_id, status)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, key) DO NOTHING
	`, userID, key, orderID, status)
}

func (q *Query) InsertUser(ctx context.Context, email string, hash []byte) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		INSERT INTO users (email, hash)
		VALUES ($1, $2)
		RETURNING id, email
	`, email, hash)
}

func (q *Query) InsertRefreshToken(ctx context.Context, userID int, hash []byte, expiresAt time.Time) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, hash, expiresAt)
}

func (q *Query) GetRefreshTokenForUpdate(ctx context.Context, hash []byte) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		SELECT id, user_id, expires_at, revoked_at
		FROM refresh_tokens
		WHERE token_hash = $1
		FOR UPDATE
	`, hash)
}

func (q *Query) RevokeRefreshToken(ctx context.Context, id int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE id = $1
		  AND revoked_at IS NULL
	`, id)
}

func (q *Query) RevokeUserRefreshTokens(ctx context.Context, userID int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, `
		UPDATE refresh_tokens
		SET revoked_at = NOW()
		WHERE user_id = $1
		  AND revoked_at IS NULL
	`, userID)
}

func (q *Query) GetUserByEmail(ctx context.Context, email string) pgx.Row {
	return q.DBTX.QueryRow(ctx, `
		SELECT id, email, hash
		FROM users
		WHERE email = $1
	`, email)
}
