# Checkout API

Xsolla School training project — a simplified checkout API built with Go.

Students build this service incrementally across lectures, starting from a basic HTTP server and evolving it into a production-ready system with persistence, authentication, observability, and more.

## Prerequisites

* Go 1.21+
* curl or Postman (for testing endpoints)
* A code editor (VS Code, GoLand, etc.)

## Quick Start

```bash
go run main.go

```

The server starts on `http://localhost:8080`.

## Architecture & Core Features

* **In-Memory Store:** Manages items, users, orders, carts, and idempotency records.
* **Cart TTL Management:** Automated expiration tracking invalidates inactive carts after 30 minutes of inactivity.
* **Idempotency Support:** Ensures safe order creation using the `Idempotency-Key` request header (cached for 24 hours).
* **Conflict Handling:** Responds with `409 Conflict` when a duplicate key is reused with a different request payload.
* **Resilient Payments:** Implements payment processing with exponential backoff retries (up to 3 attempts with 100ms base delay).
* **Query Parameter Validation:** Strictly validates all query parameters and values on endpoints like `GET /items`, rejecting unrecognized keys or values with `400 Bad Request`.

## API Endpoints & Usage

### 1. Catalog Management

#### GET /items

Retrieves all items. Supports optional filtering by `category` and sorting by `price`.

* **Success Request:**
```bash
curl -i "http://localhost:8080/items?category=electronics&sort=price"

```


* **Validation Failure Example (`400 Bad Request`):**
```bash
curl -i "http://localhost:8080/items?category=invalid_category"

```



---

### 2. Cart Operations

#### PATCH /user/cart/items/:id

Updates item quantity in a user's shopping cart.

```bash
curl -i -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "quantity": 3}'

```

#### DELETE /user/cart/items/:id

Removes an item from the cart.

```bash
curl -i -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1}'

```

---

### 3. Checkout & Order Processing

#### POST /user/orders

Processes payments with retries and creates an order. Requires an `Idempotency-Key` header.

* **Missing Idempotency Key (`400 Bad Request`):**
```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "items": [{"item_id": 1, "quantity": 1}]
  }'

```


* **Successful Order Placement (`201 Created` or `402 Payment Required`):**
```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Idempotency-Key: req-token-001" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "items": [{"item_id": 1, "quantity": 1}]
  }'

```


* **Retry with Same Key & Same Payload (Returns Cached Response):**
```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Idempotency-Key: req-token-001" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "items": [{"item_id": 1, "quantity": 1}]
  }'

```


* **Retry with Same Key & Different Payload (`409 Conflict`):**
```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Idempotency-Key: req-token-001" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1,
    "items": [{"item_id": 2, "quantity": 5}]
  }'

```



## Running Tests

```bash
go test -v ./...

```

## Branch Guide

Each lecture has two branches:

| Branch | Purpose |
| --- | --- |
| `week-XX/lecture-XX` | **Starter** — scaffold with TODOs and pre-written tests. Fork from here at the start of class. |
| `week-XX/lecture-XX-final` | **Final** — completed code matching the lecture. Compare your work against this. |

### Available Branches

* `week-01/lecture-01` — Intro to HTTP and JSON APIs (starter)
* `week-01/lecture-01-final` — Intro to HTTP and JSON APIs (completed)

## Project Structure

```
checkout-api/
├── main.go                   # HTTP server entry point
├── models/models.go          # Domain models (Item, Cart, Order, User)
├── store/store.go            # In-memory storage, TTL logic, & payment retries
├── handlers/handlers.go      # HTTP handlers & query validations
└── handlers/handlers_test.go # Handler integration & unit tests

```

## Postman Collection
[<img src="https://run.pstmn.io/button.svg" alt="Run In Postman" style="width: 128px; height: 32px;">](https://app.getpostman.com/run-collection/36429962-62ac247d-bb5d-46c7-850b-8986b065578a?action=collection%2Ffork&source=rip_markdown&collection-url=entityId%3D36429962-62ac247d-bb5d-46c7-850b-8986b065578a%26entityType%3Dcollection%26workspaceId%3D5da898b3-3674-4f8b-bd0f-38dd5c86b157)
## License

Internal — Xsolla School use only.