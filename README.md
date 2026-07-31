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
# E-Commerce API Documentation & Test Guide

This project is a RESTful API service simulating user cart operations, item catalog management, orders, and payment processing.

---

##  Quick Start

To start the server locally:

```bash
go run main.go
```

Base URL: `http://localhost:8080`

---

## Endpoint Map & `curl` Examples

---

### 1. Items

#### 🔹 Fetch All Items (Filtering & Caching)
Filters items by category and sorts by price. Returns a `Cache-Control` header in the response.

```bash
curl -i "http://localhost:8080/items?category=electronics&sort=price"
```

#### 🔹 Get Single Item (`GET /items/{id}`)
```bash
curl -i http://localhost:8080/items/1
```

---

### 2. Cart Management

#### 🔹 Fetch Cart (`GET /user/cart`)
```bash
curl -i http://localhost:8080/user/cart -H "X-User-ID: 1"
```

#### 🔹 Create Cart & Add Items (`POST /user/cart`)
```bash
curl -i -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d "{\"user_id\": 1, \"items\": [{\"item_id\": 1, \"quantity\": 2}]}"
```

#### 🔹 Update Item Quantity in Cart (`PATCH /user/cart/items/{id}`)
* Returns `400 Bad Request` if `quantity <= 0`.
* On success, returns the updated cart JSON.

```bash
curl -i -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d "{\"user_id\": 1, \"quantity\": 3}"
```

#### 🔹 Remove Item from Cart (`DELETE /user/cart/items/{id}`)
* If the last item is removed, the entire cart is deleted.
* On success, returns `204 No Content`.

```bash
curl -i -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d "{\"user_id\": 1}"
```

---

### 3. Orders & Payment (`POST /user/orders`)

####  a) Missing Idempotency Key (`400 Bad Request`)
```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -d "{\"user_id\": 1}"
```
*Expected Response:* `400 Bad Request` (`idempotency key required`)

####  b) Successful Order (`201 Created`)
When an order is created successfully, the user's cart is automatically deleted.
```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-key-100" \
  -d "{\"user_id\": 1, \"items\": [{\"item_id\": 2, \"quantity\": 1}]}"
```

####  c) Retry Request - Idempotency Logic (24h Cached Response)
Retrying with the same `Idempotency-Key` and **identical body** does not re-process payment; it returns the previously cached response:
```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-key-100" \
  -d "{\"user_id\": 1, \"items\": [{\"item_id\": 2, \"quantity\": 1}]}"
```

####  d) Same Key, Different Body (`409 Conflict`)
Using the same `Idempotency-Key` with a **different request body** triggers a conflict error:
```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-key-100" \
  -d "{\"user_id\": 1, \"items\": [{\"item_id\": 3, \"quantity\": 5}]}"
```
*Expected Response:* `409 Conflict`

####  e) Payment Failed (`402 Payment Required`)
If the mock payment service fails, it returns `402 Payment Required` (retries internally using exponential backoff: 100ms → 200ms → 400ms).

---

### 4. Order History

#### 🔹 Fetch User Order History (`GET /users/{id}/orders`)
```bash
curl -i http://localhost:8080/users/1/orders
```

---

## ⚙️ Business Rules & Features

1. **Cart TTL / Aging:**
   * Resets and deletes the cart state after **30 minutes of inactivity**.
   * Any subsequent request to a deleted cart returns `404 Not Found`.

2. **Idempotency Mechanism:**
   * Order placement requires an `Idempotency-Key` header.
   * Successful responses are cached for 24 hours.

3. **HTTP Caching:**
   * Item collection requests return a `Cache-Control` header for HTTP caching on the client side.

## License

Internal — Xsolla School use only.
