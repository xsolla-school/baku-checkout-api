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



## Week 1

### API Report: curl Examples

Start the server:

```bash
go run main.go
```

#### 1. Create a cart for the examples

```powershell
curl.exe -i -X POST http://localhost:8080/cart/new -H "Content-Type: application/json" -d '{\"user_id\":1,\"items\":[{\"item_id\":1,\"quantity\":2},{\"item_id\":2,\"quantity\":1}]}'
```

Expected status: `201 Created`.

#### 2. PATCH an item's quantity

This changes item `1` in user `1`'s cart to a quantity of `3`.

```powershell
curl.exe -i -X PATCH http://localhost:8080/user/cart/items/1 -H "Content-Type: application/json" -d '{\"user_id\":1,\"quantity\":3}'
```

Expected status: `200 OK`. The returned cart contains item `1` with
`"quantity":3`.

#### 3. DELETE an item

This removes item `2` from user `1`'s cart.

```powershell
curl.exe -i -X DELETE http://localhost:8080/user/cart/items/2 -H "Content-Type: application/json" -d '{\"user_id\":1}'
```

Expected status: `204 No Content` with an empty response body.

#### 4. Submit an order and retry with the same idempotency key

Submit the order with a new idempotency key:

```powershell
curl.exe -i -X POST http://localhost:8080/user/orders -H "Content-Type: application/json" -H "Idempotency-Key: order-user-1-001" -d '{\"user_id\":1,\"items\":[{\"item_id\":1,\"quantity\":3}]}'
```

Retry the identical request with the **same** key:

```powershell
curl.exe -i -X POST http://localhost:8080/user/orders -H "Content-Type: application/json" -H "Idempotency-Key: order-user-1-001" -d '{\"user_id\":1,\"items\":[{\"item_id\":1,\"quantity\":3}]}'
```

The retry returns the previously stored payment instead of creating a new
one. Confirm that both responses have the same `payment_id`; the retry also
contains `"id_key_exists":true`.

The mock payment service can fail randomly even after its automatic retries.
If the first request returns `402 Payment Required`, use a new idempotency key
and repeat the example.

#### 5. Submit an order without an idempotency key

```powershell
curl.exe -i -X POST http://localhost:8080/user/orders -H "Content-Type: application/json" -d '{\"user_id\":1,\"items\":[{\"item_id\":1,\"quantity\":3}]}'
```

Expected status: `400 Bad Request`.

Expected response:

```text
missing Idempotency-Key
```

#### 6. GET all available items

```powershell
curl.exe -i -X GET http://localhost:8080/items
```

Expected status: `200 OK`.

#### 7. GET one item by ID

This retrieves item `1`.

```powershell
curl.exe -i -X GET http://localhost:8080/items/1
```

Expected status: `200 OK`. Using an ID that does not exist, such as `999`,
returns `404 Not Found`.

#### 8. GET a user's cart

The user ID for this endpoint is supplied in the `X-User-ID` header.

```powershell
curl.exe -i -X GET http://localhost:8080/cart/user -H "X-User-ID: 1"
```

Expected status: `200 OK`. If user `1` has a cart, the response contains its
cart ID. Omitting the `X-User-ID` header returns `400 Bad Request`.

#### 9. Create an order

The `POST /item` handler creates and pays for an order. Its request uses the
`line_items` field.

```powershell
curl.exe -i -X POST http://localhost:8080/item -H "Content-Type: application/json" -d '{\"user_id\":1,\"line_items\":[{\"item_id\":1,\"quantity\":1},{\"item_id\":2,\"quantity\":2}]}'
```

Expected status after a successful payment: `200 OK`. The response contains
the created order, calculated total, and `"status":"paid"`.

The mock payment service can fail randomly. In that case, the endpoint returns
`402 Payment Required`; run the command again to make another attempt.

#### 10. GET a user's order history

Run the create-order example successfully first, then retrieve all orders for
user `1`:

```powershell
curl.exe -i -X GET http://localhost:8080/users/1/orders
```

Expected status: `200 OK`. If the user has no orders, the current handler
returns `400 Bad Request` with `no orders`.
