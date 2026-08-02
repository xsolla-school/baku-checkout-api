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

### API REPORTS

#### Create a cart and add items
Creates a new cart for `user_id 8` containing the specified items.
```curl
curl.exe -i -X POST http://localhost:8080/user/cart -H "Content-Type: application/json" -d "{\"user_id\":8,\"items\":[{\"item_id\":1,\"quantity\":4},{\"item_id\":2,\"quantity":3}]}"
```

#### Get user cart
Retrieves cart for `user_id 8`.
```curl
curl.exe -i http://localhost:8080/user/cart -H "X-User-ID: 8"
```

#### Update the quantity of the item in the cart
Retrieves cart details for `user_id 8` reflect updated item quantities.
```curl
curl.exe -i -X PATCH http://localhost:8080/user/cart/items/1 -H "Content-Type: application/json" -d "{\"user_id\":8,\"quantity\":10}"
```

#### Delete item from the cart
Removes `item_id 1` from the cart for `user_id 8`.
```curl
curl.exe -i -X DELETE http://localhost:8080/user/cart/items/1 -H "Content-Type: application/json" -d "{\"user_id\":8}"
```

#### Place the order
Creates an order from `user_id 8`'s cart using `Idempotency-Key 100`, then clears and retrieves the cart.
```curl
curl.exe -i -X POST http://localhost:8080/user/order -H "Idempotency-Key: 100" -H "Content-Type: application/json" -d "{\"user_id\":8}"
```

#### Get item by id
Retrieves store item with `item_id 1`.
```curl
curl.exe -i http://localhost:8080/items/1
```

#### Get items
Retrieves store items `sorted by name (ascending)` in the `Electronics category`.
```curl
curl.exe -i "http://localhost:8080/items?sort=name&order=asc&category=Electronics"
```

#### Get all user orders
Retrieves the order history for `user_id 8`.
```curl
curl.exe -i http://localhost:8080/users/8/orders
```

#### Create orders
Creates an order with line items for `user_id 4`.
```curl
curl.exe -i -X POST http://localhost:8080/orders -H "Content-Type: application/json" -d "{\"user_id\":4,\"items\":[{\"item_id\":1,\"quantity\":2,\"price\":1500},{\"item_id\":2,\"quantity\":1,\"price\":200},{\"item_id\":3,\"quantity\":3,\"price\":70}]}"
```

### Process

#### Mock Payment
Payment processing utilizes an exponential backoff strategy with up to 3 retries. The initial retry delay is 500 ms and doubles after each failure (500 ms, 1000 ms, 2000 ms). Payment outcome is randomized on every attempt.

## License
Internal — Xsolla School use only.

