package storage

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

func (q *Query) GetItems(ctx context.Context) (pgx.Rows, error) {
	return q.DBTX.Query(ctx, "select id, name, description, price, stock, created_at from items")
}

func (q *Query) GetItemByID(ctx context.Context, id int) pgx.Row {
	return q.DBTX.QueryRow(ctx, "select id, name, description, price, stock, created_at from items where id = $1", id)
}

func (q *Query) GetItemByIDForUpdate(ctx context.Context, id int) pgx.Row {
	return q.DBTX.QueryRow(ctx, "select id, name, description, price, stock, created_at from items where id = $1 FOR UPDATE", id)
}

func (q *Query) InsertOrderReturning(ctx context.Context, userID int, total int, status string) pgx.Row {
	return q.DBTX.QueryRow(ctx, "insert into orders (user_id, total, status) values ($1, $2, $3) RETURNING id", userID, total, status)
}

func (q *Query) UpdateOrderStatus(ctx context.Context, orderID int, status string) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "update orders set status = $1 where id = $2", status, orderID)
}

func (q *Query) InsertLineItem(ctx context.Context, orderID int, itemID int, price int, quantity int) (pgconn.CommandTag, error) {
	// Must be line_items, not order_items
	return q.DBTX.Exec(ctx, "insert into line_items (order_id, item_id, quantity, price) values ($1, $2, $3, $4)", orderID, itemID, quantity, price)
}

func (q *Query) DecrementItemStock(ctx context.Context, itemID int, quantity int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "update items set stock = stock - $1 where id = $2", quantity, itemID)
}

func (q *Query) DeleteCartByUserID(ctx context.Context, userID int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "delete from carts where user_id = $1", userID)
}

func (q *Query) InsertUser(ctx context.Context, email string, hash []byte) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "insert into users (email, hash) values ($1, $2)", email, hash)
}

func (q *Query) GetUserByEmail(ctx context.Context, email string) pgx.Row {
	return q.DBTX.QueryRow(ctx, "select id, email, hash from users where email = $1", email)
}

// --- Batch & Order Queries ---

func (q *Query) GetItemsByIDs(ctx context.Context, ids []int) (pgx.Rows, error) {
	return q.DBTX.Query(ctx, "SELECT id, name, description, price, stock, created_at FROM items WHERE id = ANY($1)", ids)
}

func (q *Query) GetOrdersWithItemsByUserID(ctx context.Context, userID int) (pgx.Rows, error) {
	// Must JOIN with line_items, not order_items
	return q.DBTX.Query(ctx, `
		SELECT o.id, o.user_id, o.total, o.status, li.item_id, li.quantity, li.price 
		FROM orders o
		JOIN line_items li ON o.id = li.order_id
		WHERE o.user_id = $1 
		ORDER BY o.id DESC
	`, userID)
}

// --- Cart Queries ---

func (q *Query) InsertCart(ctx context.Context, id string, userID int, updatedAt time.Time) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "INSERT INTO carts (id, user_id, updated_at) VALUES ($1, $2, $3)", id, userID, updatedAt)
}

func (q *Query) InsertCartItem(ctx context.Context, cartID string, itemID int, quantity int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "INSERT INTO cart_items (cart_id, item_id, quantity) VALUES ($1, $2, $3)", cartID, itemID, quantity)
}

func (q *Query) GetCartItems(ctx context.Context, cartID string) (pgx.Rows, error) { // name, description
	return q.DBTX.Query(ctx, `
		SELECT ci.item_id, i.name, i.description, i.price, i.stock, i.created_at, ci.quantity
		FROM cart_items ci
		JOIN items i ON ci.item_id = i.id
		WHERE ci.cart_id = $1
	`, cartID)
}

func (q *Query) GetCartMetadataByUserID(ctx context.Context, userID int) pgx.Row {
	return q.DBTX.QueryRow(ctx, "SELECT id, updated_at FROM carts WHERE user_id = $1", userID)
}

func (q *Query) GetCartIDByUserID(ctx context.Context, userID int) pgx.Row {
	return q.DBTX.QueryRow(ctx, "SELECT id FROM carts WHERE user_id = $1", userID)
}

func (q *Query) UpdateCartTTL(ctx context.Context, cartID string) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "UPDATE carts SET updated_at = NOW() WHERE id = $1", cartID)
}

func (q *Query) GetCartItemsWithPrices(ctx context.Context, cartID string) (pgx.Rows, error) {
	return q.DBTX.Query(ctx, `
		SELECT ci.item_id, ci.quantity, i.price 
		FROM cart_items ci 
		JOIN items i ON ci.item_id = i.id 
		WHERE ci.cart_id = $1`, cartID)
}

func (q *Query) UpdateCartItemQty(ctx context.Context, quantity int, cartID string, itemID int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "UPDATE cart_items SET quantity = $1 WHERE cart_id = $2 AND item_id = $3", quantity, cartID, itemID)
}

func (q *Query) DeleteCartItem(ctx context.Context, cartID string, itemID int) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "DELETE FROM cart_items WHERE cart_id = $1 AND item_id = $2", cartID, itemID)
}

func (q *Query) CountCartItems(ctx context.Context, cartID string) pgx.Row {
	return q.DBTX.QueryRow(ctx, "SELECT COUNT(*) FROM cart_items WHERE cart_id = $1", cartID)
}

// --- Idempotency Queries ---

func (q *Query) GetIdempotencyRecord(ctx context.Context, key string) pgx.Row {
	return q.DBTX.QueryRow(ctx, "SELECT response_code, response_body, request_body, created_at FROM idempotency_records WHERE key = $1", key)
}

func (q *Query) UpdateIdempotencyRecord(ctx context.Context, code int, respBody []byte, reqBody []byte, key string) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "UPDATE idempotency_records SET response_code = $1, response_body = $2, request_body = $3 WHERE key = $4", code, respBody, reqBody, key)
}

func (q *Query) InsertIdempotencyKey(ctx context.Context, key string) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "INSERT INTO idempotency_records (key, created_at) VALUES ($1, NOW())", key)
}

// --- Refresh Token Queries ---

func (q *Query) InsertRefreshToken(ctx context.Context, token string, userID int, expiresAt time.Time) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "INSERT INTO refresh_tokens (token, user_id, expires_at, is_active) VALUES ($1, $2, $3, true)", token, userID, expiresAt)
}

func (q *Query) GetRefreshToken(ctx context.Context, token string) pgx.Row {
	return q.DBTX.QueryRow(ctx, "SELECT token, user_id, expires_at, is_active FROM refresh_tokens WHERE token = $1", token)
}

func (q *Query) RevokeRefreshToken(ctx context.Context, token string) (pgconn.CommandTag, error) {
	return q.DBTX.Exec(ctx, "UPDATE refresh_tokens SET is_active = false WHERE token = $1", token)
}

// --- Garbage Collection Queries ---

func (q *Query) DeleteExpiredCarts(ctx context.Context) (pgconn.CommandTag, error) {
	// Deletes carts older than 30 minutes
	return q.DBTX.Exec(ctx, "DELETE FROM carts WHERE updated_at < NOW() - INTERVAL '30 minutes'")
}

func (q *Query) DeleteExpiredIdempotencyKeys(ctx context.Context) (pgconn.CommandTag, error) {
	// Deletes idempotency records older than 24 hours
	return q.DBTX.Exec(ctx, "DELETE FROM idempotency_records WHERE created_at < NOW() - INTERVAL '24 hours'")
}
