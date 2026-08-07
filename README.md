# Checkout API

Xsolla School training project — a simplified checkout API built with Go.

Students build this service incrementally across lectures, starting from a basic HTTP server and evolving it into a production-ready system with persistence, authentication, observability, and more.

## Prerequisites

- Go 1.21+
- curl or Postman (for testing endpoints)
- A code editor (VS Code, GoLand, etc.)

## Quick Start

```bash
go run main.go
```

The server starts on http://localhost:8080.

## Verifying Your Work

After implementing the handlers, run the pre-written tests:

```bash
go test -v ./handlers/
```

## Branch Guide

Each lecture has two branches:

| Branch | Purpose |
|--------|---------|
| `week-XX/lecture-XX` | **Starter** — scaffold with TODOs and pre-written tests. Fork from here at the start of class. |
| `week-XX/lecture-XX-final` | **Final** — completed code matching the lecture. Compare your work against this. |

### Available Branches

- `week-01/lecture-01` — Intro to HTTP and JSON APIs (starter)
- `week-01/lecture-01-final` — Intro to HTTP and JSON APIs (completed)

## Project Structure (Week 1)

```
checkout-api/
├── main.go                  # HTTP server entry point
├── models/models.go         # Domain models (Item, LineItem, Order)
├── store/store.go           # In-memory data storage
├── handlers/handlers.go     # HTTP route handlers
└── handlers/handlers_test.go # Pre-written tests (run after implementing)
```


## API Verification: curl and Postman Examples

### 0. List Items (`GET /items`)
Returns all available items as JSON. You can also filter by category and sort by price.

```bash
curl -i "http://localhost:8080/items?category=Electronics&sort=price"
```

Postman example:
- Method: `GET`
- URL: `http://localhost:8080/items?category=Electronics&sort=price`
- Body: none

---

### 1. Get Item by ID (`GET /items/{id}`)
Returns one item by ID.

```bash
curl -i http://localhost:8080/items/1
```

Postman example:
- Method: `GET`
- URL: `http://localhost:8080/items/1`
- Body: none

---

### 2. Create Direct Order (`POST /orders`)
Creates an order directly from the request body. This endpoint does not use the user's cart or `Idempotency-Key`.

```bash
curl -i -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "items": [
      {"item_id": 1, "quantity": 1},
      {"item_id": 2, "quantity": 2}
    ]
  }'
```

Postman example:
- Method: `POST`
- URL: `http://localhost:8080/orders`
- Headers: `Content-Type: application/json`
- Body: raw JSON

```json
{
  "user_id": 1,
  "items": [
    {"item_id": 1, "quantity": 1},
    {"item_id": 2, "quantity": 2}
  ]
}
```

---

### 3. Get User Orders (`GET /users/{id}/orders`)
Returns all orders for a user.

```bash
curl -i http://localhost:8080/users/1/orders
```

Postman example:
- Method: `GET`
- URL: `http://localhost:8080/users/1/orders`
- Body: none

---

### 4. Create a Cart First
Before updating or deleting cart items or placing an order, create a cart for User 1:

```bash
curl -i -X POST http://localhost:8080/cart \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "items": [
      {"item_id": 1, "quantity": 2},
      {"item_id": 2, "quantity": 1}
    ]
  }'
```

Postman example:
- Method: `POST`
- URL: `http://localhost:8080/cart`
- Headers: `Content-Type: application/json`
- Body: raw JSON

```json
{
  "user_id": 1,
  "items": [
    {"item_id": 1, "quantity": 2},
    {"item_id": 2, "quantity": 1}
  ]
}
```

---

### 5. Update Cart Item Quantity (`PATCH /user/cart/items/{id}`)
This example updates quantity of Item 1 to 3 for User 1. Returns HTTP 200 OK with the updated cart JSON.

```bash
curl -i -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "quantity": 3
  }'
```

Postman example:
- Method: `PATCH`
- URL: `http://localhost:8080/user/cart/items/1`
- Headers: `Content-Type: application/json`
- Body: raw JSON

```json
{
  "user_id": 1,
  "quantity": 3
}
```

---

### 6. Delete Cart Item (`DELETE /user/cart/items/{id}`)
This example removes Item 1 from User 1's cart. Returns HTTP 204 No Content. (If the last item in the cart is deleted, the entire cart is deleted).

```bash
curl -i -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```

Postman example:
- Method: `DELETE`
- URL: `http://localhost:8080/user/cart/items/1`
- Headers: `Content-Type: application/json`
- Body: raw JSON

```json
{
  "user_id": 1
}
```

---

### 7. Place Order — Missing Idempotency-Key (Returns HTTP 400)
Attempting to place an order without the required header will fail with HTTP 400 Bad Request.

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```

Postman example:
- Method: `POST`
- URL: `http://localhost:8080/user/orders`
- Headers: `Content-Type: application/json`
- Body: raw JSON

```json
{
  "user_id": 1
}
```

---

### 8. Place Order — Success with Idempotency-Key (Returns HTTP 201)
Places an order from the user's cart. Returns HTTP 201 Created and deletes the cart upon successful payment.

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Idempotency-Key: order-key-abc-123" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```

Postman example:
- Method: `POST`
- URL: `http://localhost:8080/user/orders`
- Headers: `Idempotency-Key: order-key-abc-123`, `Content-Type: application/json`
- Body: raw JSON

```json
{
  "user_id": 1
}
```

---

### 9. Place Order — Retry with Same Idempotency-Key (Cached Response)
Executing the exact same command again returns the cached response (cached for 24h) without re-processing the order or payment.

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Idempotency-Key: order-key-abc-123" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```

Postman example:
- Method: `POST`
- URL: `http://localhost:8080/user/orders`
- Headers: `Idempotency-Key: order-key-abc-123`, `Content-Type: application/json`
- Body: raw JSON

```json
{
  "user_id": 1
}
```

---

### 10. Place Order — Same Idempotency-Key With Different Body (Returns HTTP 409)

Reusing an `Idempotency-Key` with a different request body returns HTTP 409 Conflict.

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Idempotency-Key: order-key-abc-123" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 2
  }'
```

Postman example:
- Method: `POST`
- URL: `http://localhost:8080/user/orders`
- Headers: `Idempotency-Key: order-key-abc-123`, `Content-Type: application/json`
- Body: raw JSON

```json
{
  "user_id": 2
}
```

---

## New Homework & Lecture Features (Week 2 Lecture 1)


> The following examples are new additions for Lecture 1 (Database Fundamentals) homework presentation.

### 11. User Sign Up (`POST /signup`)
Creates a new user record in the `users` table.

```bash
curl -i -X POST http://localhost:8080/signup \
  -H "Content-Type: application/json" \
  -d '{
    "username": "mentor_user",
    "password": "password123"
  }'
```

Postman example:
- Method: `POST`
- URL: `http://localhost:8080/signup`
- Headers: `Content-Type: application/json`
- Body: raw JSON

```json
{
  "username": "mentor_user",
  "password": "password123"
}
```

---

### 12. Get User Cart (`GET /cart/users/{id}`)
Retrieves the active cart for a specific user from the database.

```bash
curl -i "http://localhost:8080/cart/users/1"
```

Postman example:
- Method: `GET`
- URL: `http://localhost:8080/cart/users/1`
- Body: none

---

### 13. Race Condition Demo (`cmd/race_demo`)
Demonstrates how `SELECT FOR UPDATE` prevents overselling when multiple goroutines attempt to purchase the last item simultaneously.

```bash
go run ./cmd/race_demo/main.go
```

---

### 14. NoSQL / Redis Operations Demo (`cmd/nosql_demo`)
Demonstrates simple Redis key-value CRUD operations (Create/Set, Read/Get, Update, Delete/Del, TTL Expiration).

```bash
go run ./cmd/nosql_demo/main.go
```

---

### 15. Database Performance & Triggers Verification (`psql`)

To demonstrate the compound index performance and PostgreSQL stored functions/triggers to your mentor:

1. **Verify Compound Index (`idx_orders_user_id_status`)**:
   ```sql
   psql -U postgres -d postgres -c "EXPLAIN ANALYZE SELECT * FROM orders WHERE user_id = 1 AND status = 'completed';"
   ```

2. **Test Stock Check Function & Procedure**:
   ```sql
   psql -U postgres -d postgres -c "SELECT check_item_stock(1);"
   psql -U postgres -d postgres -c "CALL increase_item_stock(1, 10);"
   ```

3. **Verify Auto-Updating `updated_at` Trigger**:
   ```sql
   psql -U postgres -d postgres -c "UPDATE items SET price = price + 100 WHERE id = 1;"
   psql -U postgres -d postgres -c "SELECT id, name, updated_at FROM items WHERE id = 1;"
   ```

---

## License

Internal — Xsolla School use only.

