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
go test -v ./handler/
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

# API Documentation

```
# API Testing with cURL

Base URL:

```bash
http://localhost:8080
```

---

# Complete API List

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/items` | Get all items in stock |
| GET | `/items/{id}` | Get item by ID |
| POST | `/user` | Create user |
| GET | `/users/{id}` | Get user by ID |
| POST | `/user/order` | Create order |
| GET | `/users/{id}/orders` | Get order history |
| GET | `/user/cart` | Get user cart |
| POST | `/user/cart` | Create cart and add items |
| PATCH | `/user/cart/items/` | Update cart item |
| DELETE | `/user/cart/items/` | Delete cart item |



## Items

### Get All Items

```bash
curl -X GET http://localhost:8080/items
```

---

### Get Item By ID

```bash
curl -X GET http://localhost:8080/items/1
```

---

# Users

## Create User

```bash
curl -X POST http://localhost:8080/user \
-H "Content-Type: application/json" \
-d '{
  "id": 1,
  "name": "Ayan",
  "age": 20
}'
```

---

## Get User By ID

```bash
curl -X GET http://localhost:8080/users/1
```

---

# Orders

## Create Order

Requires a unique `Idempotency-Key` for every order.

```bash
curl -X POST http://localhost:8080/user/order \
-H "Content-Type: application/json" \
-H "Idempotency-Key: order-001" \
-d '{
  "user_id": 1,
  "items": [
    {
      "item_id": 1,
      "quantity": 2
    },
    {
      "item_id": 3,
      "quantity": 1
    }
  ]
}'
```

---

## Get User Order History

```bash
curl -X GET http://localhost:8080/users/1/orders
```

---

# Cart

## Get User Cart

Requires an existing user ID.

```bash
curl -X GET http://localhost:8080/user/cart \
-H "X-User-ID: 1"
```

---

## Create Cart and Add Items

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

---

## Update Cart Item Quantity

```bash
curl -X PATCH http://localhost:8080/user/cart/items/ \
-H "Content-Type: application/json" \
-d '{
  "user_id": 1,
  "quantity": 2
}'
```

---

## Delete Cart Item

```bash
curl -X DELETE http://localhost:8080/user/cart/items/ \
-H "Content-Type: application/json" \
-d '{
  "user_id": 1
}'
```

---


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
