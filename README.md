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


## API Verification & curl Examples

### 0. Prerequisite: Create a Cart First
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

---

### 1. Update Cart Item Quantity (`PATCH /user/cart/items/{id}`)
This example updates quantity of Item 1 to 3 for User 1. Returns HTTP 200 OK with the updated cart JSON.

```bash
curl -i -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "quantity": 3
  }'
```

---

### 2. Delete Cart Item (`DELETE /user/cart/items/{id}`)
This example removes Item 1 from User 1's cart. Returns HTTP 204 No Content. (If the last item in the cart is deleted, the entire cart is deleted).

```bash
curl -i -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```

---

### 3. Place Order — Missing Idempotency-Key (Returns HTTP 400)
Attempting to place an order without the required header will fail with HTTP 400 Bad Request.

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```

---

### 4. Place Order — Success with Idempotency-Key (Returns HTTP 201)
Places an order from the user's cart. Returns HTTP 201 Created and deletes the cart upon successful payment.

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Idempotency-Key: order-key-abc-123" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```

---

### 5. Place Order — Retry with Same Idempotency-Key (Cached Response)
Executing the exact same command again returns the cached response (cached for 24h) without re-processing the order or payment.

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Idempotency-Key: order-key-abc-123" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```
---

### 6. Place Order — Same Idempotency-Key With Different Body (Returns HTTP 409)

Reusing an `Idempotency-Key` with a different request body returns HTTP 409 Conflict.

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Idempotency-Key: order-key-abc-123" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 2
  }'
```
---

## License

Internal — Xsolla School use only.
