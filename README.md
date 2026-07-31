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

## License

Internal — Xsolla School use only.


# Checkout API

In-memory checkout API built with Go and the standard `net/http` package.

## Features

- Items management
- Order creation
- Order history by user
- User carts
- Update cart item quantity
- Remove cart items
- Idempotent order creation
- Payment retry with exponential backoff
- Query parameters and HTTP caching

## Run

```bash
go run .
```

The server starts on:

```
http://localhost:8080
```

## API Endpoints

### Items

#### GET /items

Returns all items.

```bash
curl http://localhost:8080/items
```

Filter by category:

```bash
curl "http://localhost:8080/items?category=Electronics"
```

Sort by price:

```bash
curl "http://localhost:8080/items?sort=price"
```

Filter and sort:

```bash
curl "http://localhost:8080/items?category=Electronics&sort=price"
```

#### GET /items/{id}

Returns a single item.

```bash
curl http://localhost:8080/items/1
```

### Cart

#### POST /user/cart

Creates a cart and adds items.

```bash
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "items": [
      {
        "item_id": 1,
        "quantity": 2
      },
      {
        "item_id": 2,
        "quantity": 1
      }
    ]
  }'
```

#### GET /user/cart

Returns the user's cart.

```bash
curl http://localhost:8080/user/cart \
  -H "X-User-ID: 1"
```

#### PATCH /user/cart/items/{id}

Updates the quantity of a cart item.

```bash
curl -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "quantity": 3
  }'
```

Quantity must be greater than 0.

#### DELETE /user/cart/items/{id}

Removes an item from the cart.

If the removed item is the last item, the whole cart is deleted.

```bash
curl -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```

Successful response:

```
204 No Content
```

### Orders

#### POST /orders

Creates an order.

The request requires an `Idempotency-Key` header.

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
  -d '{
    "user_id": 1,
    "items": [
      {
        "item_id": 1,
        "quantity": 2
      }
    ]
  }'
```

Successful response:

```
201 Created
```

Payment failure:

```
402 Payment Required
```

The idempotency response is cached for 24 hours.

Sending the same request again with the same `Idempotency-Key` returns the previously saved response instead of creating another order or processing payment again.

Example retry:

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: 550e8400-e29b-41d4-a716-446655440000" \
  -d '{
    "user_id": 1,
    "items": [
      {
        "item_id": 1,
        "quantity": 2
      }
    ]
  }'
```

##### Missing Idempotency-Key

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "items": [
      {
        "item_id": 1,
        "quantity": 2
      }
    ]
  }'
```

Expected response:

```
400 Bad Request
```

#### GET /users/{id}/orders

Returns all orders belonging to a user.

```bash
curl http://localhost:8080/users/1/orders
```

### Payment Retry

Payment processing uses retry logic with exponential backoff:

```
100ms → 200ms → 400ms
```

A payment can fail randomly to simulate a real payment service.

## Error Responses

| Status | Meaning |
|--------|---------|
| 200 | Successful GET/PATCH |
| 201 | Resource created |
| 204 | Item deleted successfully |
| 400 | Invalid request |
| 404 | Resource not found |
| 409 | Conflict |
| 402 | Payment failed |
| 405 | Method not allowed |

## Task Checklist

- [ ] PATCH /user/cart/items/{id}
- [ ] DELETE /user/cart/items/{id}
- [ ] POST /user/orders
- [ ] Idempotency-Key validation
- [ ] 24-hour idempotency cache
- [ ] Payment retry with exponential backoff
- [ ] Cart deletion after successful order
- [ ] GET /users/{id}/orders
- [ ] Query parameters
- [ ] HTTP Cache-Control header