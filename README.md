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

# API Documentation

## Items

---

## Get All Items

Returns all items currently available in stock.

### Request

```
GET /items
```

Example:

```
GET http://localhost:8080/items
```

---

## Get Item By ID

Returns an item by its ID.

### Request

```
GET /items/{id}
```

Example:

```
GET http://localhost:8080/items/1
```

---

# Users

---

## Create User

Creates a new user.

### Request

```
POST /user
```

### Headers

```
Content-Type: application/json
```

### Body

```json
{
  "id": 1,
  "name": "Ayan",
  "age": 20
}
```

---

## Get User By ID

Returns user information by ID.

### Request

```
GET /users/{id}
```

Example:

```
GET http://localhost:8080/users/1
```

---

# Orders

---

## Create Order

Creates an order for a specific user.

### Request

```
POST /user/order
```

### Required Headers

```
Content-Type: application/json
Idempotency-Key: unique-key
```

The `Idempotency-Key` is required for every order request.

It prevents duplicate orders when the same request is sent multiple times.

---

### Request Body

```json
{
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
}
```

Example:

```
POST http://localhost:8080/user/order
```

---

## Get User Order History

Returns all orders created by a specific user.

### Request

```
GET /users/{id}/orders
```

Example:

```
GET http://localhost:8080/users/1/orders
```

---

# Cart

---

## Get User Cart

Returns the cart of an existing user.

### Request

```
GET /user/cart
```

### Required Header

```
X-User-ID: user_id
```

Example:

```
X-User-ID: 1
```

The user ID must already exist in the system.

---

## Create Cart and Add Items

Creates a user cart and adds items to it.

### Request

```
POST /user/cart
```

### Headers

```
Content-Type: application/json
```

### Body

```json
{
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
}
```

---

# Cart Item Operations

---

## Update Cart Item Quantity

Updates the quantity of an item in the cart.

### Request

```
PATCH /user/cart/items/
```

### Headers

```
Content-Type: application/json
```

### Body

```json
{
  "user_id": 1,
  "quantity": 2
}
```

---

## Delete Cart Item

Removes an item from the user's cart.

### Request

```
DELETE /user/cart/items/
```

### Headers

```
Content-Type: application/json
```

### Body

```json
{
  "user_id": 1
}
```

---

# API Summary

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/items` | Get all items in stock |
| GET | `/items/{id}` | Get item by ID |
| POST | `/user` | Create user |
| GET | `/users/{id}` | Get user by ID |
| POST | `/user/order` | Create order |
| GET | `/users/{id}/orders` | Get user order history |
| GET | `/user/cart` | Get user cart |
| POST | `/user/cart` | Create cart and add items |
| PATCH | `/user/cart/items/` | Update cart item |
| DELETE | `/user/cart/items/` | Delete cart item |

---

# Example Usage Flow

## 1. Create User

Request:

```
POST /user
```

Body:

```json
{
  "id": 1,
  "name": "Ayan",
  "age": 20
}
```

---

## 2. View Available Items

Request:

```
GET /items
```

---

## 3. Create User Cart

Request:

```
POST /user/cart
```

Body:

```json
{
  "user_id": 1,
  "items": [
    {
      "item_id": 1,
      "quantity": 2
    }
  ]
}
```

---

## 4. View Cart

Request:

```
GET /user/cart
```

Header:

```
X-User-ID: 1
```

---

## 5. Create Order

Request:

```
POST /user/order
```

Headers:

```
Idempotency-Key: order-001
Content-Type: application/json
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
