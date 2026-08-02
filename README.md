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

### POST /orders

Creates an order with mock payment processing.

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

## Tasks

### Update the quantity

what is implemented : PATCH /user/cart/items/{id}

```shell
curl -X PATCH http://localhost:8080/user/cart/items/2 \
  -H "Content-Type: application/json" \
  -d "{\"user_id\":1,\"quantity\":3}"
```
It is updates quantity of item in user's cart.

- Request body:
```json
{
  "user_id": ID,
  "quantity": INT
}
```
Failures:
- You will get 400 Bad Request when you send quantity less than or equal to 0
- You will get 404 Not Found when you sent a user id that does not have a cart
- You will get 404 Not Found when you sent item that does not exist in cart

Succeses:
- you will get 200 OK if everything okay and you get updated cart.


### Deleting Item from cart
what is implemented : DELETE /user/cart/items/{id}

```shell
curl -X DELETE http://localhost:8080/user/cart/items/2 \
  -H "Content-Type: application/json" \
  -d "{\"user_id\":1}"
```

It is removes item from user's cart.

- Request body:
```json
{
  "user_id": ID
}
```
Failures:
- You will get 404 Not Found when cart does not exist
- You will get 404 Not Found when item does not exist in cart

Succeses:
- you will get 204 NO Content 

Condotions:
Cart is deleted when you delete last item from cart

### Place order from cart with idempotency key
what is implemented : POST /user/orders

```shell
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-1-attempt-1" \
  -d "{\"user_id\":1}"
```

It create order of user's cart

- Request body:
```json
{
  "user_id": ID
}
```
Failures:
- You will get 400 Bad Request when idempotency-key header is missing
- You will get 400 Bad Request when user_id is false
- You will get 404 Not Found when cart does not exist or if it is empty
- You will get 400 Bad Request when any item in cart does not exist
- You will get 400 Bad Request when any item's quantity greater than stock 
- You will get 402 Payment Required when payment fails.

Successes:
- You will get 201 Created when payment succeeds and it will create order and show payment result as json also deletes cart if order is successfull

Conditions:
- if the same Idempotency-Key is sent again within 24 hours, return the saved response instead of creating a new order

