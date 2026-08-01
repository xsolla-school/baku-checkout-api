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

## Resources used while doing task:

https://www.youtube.com/watch?v=N9LhKjPibuU&t=3s
https://www.youtube.com/watch?v=4LugRtLO_jg&t=306s

 
 ## Curl Examples

 # Patch

 curl -i -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "quantity": 3
  }'

# Invalid Quantity
 curl -i -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "quantity": 0
  }'

# Delete

curl -i -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'

# Post

curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-key-100" \
  -d '{
    "user_id": 1
  }'

# Retry with the same idempotency key

curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-key-100" \
  -d '{
    "user_id": 1
  }'


# Missing Idempotency Key(Bad request)

curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'

# Fine-Grained Control: Idempotency key control(409 Conflict)

curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-key-100" \
  -d '{
    "user_id": 2
  }'