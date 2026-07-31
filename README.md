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

## API Endpoints

### GET /items

Returns all available items.

```bash
curl http://localhost:8080/items
```

### Cart — POST /user/cart

Creates a cart for a user with the given items.

```bash
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "items": [{"item_id": 1, "quantity": 2}]}'
```

### Cart — GET /user/cart

Returns the user's cart (requires `X-User-ID` header).

```bash
curl http://localhost:8080/user/cart -H "X-User-ID: 1"
```

### Cart — PATCH /user/cart/items/{id}

Updates the quantity of an item in the user's cart.

```bash
curl -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "quantity": 5}'
```

### Cart — DELETE /user/cart/items/{id}

Removes an item from the user's cart. Returns `204 No Content` on success.
Deleting the last item removes the cart entirely.

```bash
curl -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1}'
```

### POST /user/orders

Places an order from the user's current cart. Requires an `Idempotency-Key` header
to prevent duplicate charges on retry. On success (`201`) the cart is deleted;
on payment failure (`402`) the cart is preserved.

```bash
# First attempt (201)
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
  -d '{"user_id": 1}'

# Retry with the same key — returns cached response (idempotent)
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
  -d '{"user_id": 1}'

# Missing Idempotency-Key — 400 Bad Request
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1}'

# Different body with existing key — 409 Conflict
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
  -d '{"user_id": 2}'
```

### POST /orders

Creates an order with mock payment processing (legacy — accepts inline items).

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "items": [{"item_id": 1, "quantity": 2}]}'
```

## Running Tests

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
└── handlers/handlers_test.go # Table-driven handler tests
```

## License

Internal — Xsolla School use only.
