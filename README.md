# Checkout API

Xsolla School training project — a simplified checkout API built with Go.

This project simulates a small e-commerce checkout service. Throughout the course, the API is extended step by step with cart management, order processing, payment simulation, idempotency, and additional backend concepts.

---

## Features

* View available products
* Create and retrieve shopping carts
* Update item quantities
* Remove items from a cart
* Create orders from carts
* Mock payment processing
* Idempotent order creation using the `Idempotency-Key` header
* Table-driven handler tests

---

## Prerequisites

* Go 1.21+
* curl or Postman
* VS Code, GoLand, or another Go IDE

---

## Quick Start

Run the server:

```bash
go run main.go
```

The API starts on:

```
http://localhost:8080
```

---

# API Endpoints

## Items

### Get all items

```http
GET /items
```

Example:

```bash
curl http://localhost:8080/items
```

---

## Cart

### Create cart

```http
POST /user/cart
```

```bash
curl -X POST http://localhost:8080/user/cart \
-H "Content-Type: application/json" \
-d '{
  "user_id":1,
  "items":[
    {
      "item_id":1,
      "quantity":2
    }
  ]
}'
```

---

### Get cart

```http
GET /user/cart
```

Requires the `X-User-ID` header.

```bash
curl http://localhost:8080/user/cart \
-H "X-User-ID: 1"
```

---

### Update cart item quantity

```http
PATCH /user/cart/items/{id}
```

Example:

```bash
curl -X PATCH http://localhost:8080/user/cart/items/1 \
-H "Content-Type: application/json" \
-d '{
  "user_id":1,
  "quantity":3
}'
```

Response:

* `200 OK`
* Updated cart JSON

---

### Delete cart item

```http
DELETE /user/cart/items/{id}
```

Example:

```bash
curl -X DELETE http://localhost:8080/user/cart/items/1 \
-H "Content-Type: application/json" \
-d '{
  "user_id":1
}'
```

Response:

```
204 No Content
```

If the deleted item is the last item in the cart, the entire cart is removed.

---

## Orders

### Create order from cart

```http
POST /user/orders
```

Headers:

```
Content-Type: application/json
Idempotency-Key: abc123
```

Example:

```bash
curl -X POST http://localhost:8080/user/orders \
-H "Content-Type: application/json" \
-H "Idempotency-Key: abc123" \
-d '{
  "user_id":1
}'
```

Response:

```
201 Created
```

The cart is deleted after a successful payment.

---

### Retry with the same Idempotency-Key

Sending the same request with the same key returns the previously created order without creating a new one.

```bash
curl -X POST http://localhost:8080/user/orders \
-H "Content-Type: application/json" \
-H "Idempotency-Key: abc123" \
-d '{
  "user_id":1
}'
```

Response:

```
201 Created
```

Returns the cached order.

---

### Missing Idempotency-Key

```bash
curl -X POST http://localhost:8080/user/orders \
-H "Content-Type: application/json" \
-d '{
  "user_id":1
}'
```

Response:

```
400 Bad Request
```

---

## Running Tests

Run all handler tests:

```bash
go test -v ./handlers/
```

---

## Project Structure

```
checkout-api/
├── main.go
├── models/
│   └── models.go
├── store/
│   └── store.go
├── handlers/
│   ├── handlers.go
│   ├── helpers.go
│   └── handlers_test.go
└── README.md
```

---

## Technologies

* Go
* net/http
* encoding/json
* In-memory storage
* Table-driven tests

---

## Future Improvements

* Cart expiration (TTL)
* Persistent database
* Authentication
* Payment provider integration
* Request logging
* Metrics
* Docker support

---

## License

Internal — Xsolla School use only.
