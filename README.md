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

Seed catalog (prices are in cents):

| ID | Name | Category | Price |
|----|------|----------|-------|
| 1 | Laptop | electronics | 120000 |
| 2 | Mouse | accessories | 2500 |
| 3 | Keyboard | accessories | 8000 |

## Endpoints

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/items` | List catalog items (`?category=`, `?sort=id\|name\|price`) |
| GET | `/items/{id}` | One catalog item |
| POST | `/orders` | Place an order from items in the request body |
| GET | `/users/{id}/orders` | Order history |
| GET | `/user/cart` | The caller's cart (`X-User-ID` header) |
| POST | `/user/cart` | Create a cart |
| PATCH | `/user/cart/items/{id}` | Update a line item's quantity |
| DELETE | `/user/cart/items/{id}` | Remove a line item |
| POST | `/user/orders` | Place an order from the cart (idempotent) |

## Cart

A cart expires after **30 minutes of inactivity**. Every cart operation —
create, read, update, delete — resets the timer, so only an idle cart ages
out. Once expired it is dropped entirely: the next read reports no cart, and
creating a new one succeeds rather than returning `409`.

### Create a cart

```bash
curl -X POST localhost:8080/user/cart \
  -d '{"user_id":1,"items":[{"item_id":1,"quantity":1},{"item_id":2,"quantity":2}]}'
```

```json
{"id":"cart_1785437563535754000","user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000},{"item_id":2,"quantity":2,"price":2500}]}
```

Line prices are captured from the catalog at add time, so the client cannot set them.

### Read the cart

```bash
curl -H 'X-User-ID: 1' localhost:8080/user/cart
```

### PATCH — update the quantity

```bash
curl -X PATCH localhost:8080/user/cart/items/2 \
  -d '{"user_id":1,"quantity":3}'
```

`200 OK` with the updated cart — item 2 is now quantity 3:

```json
{"id":"cart_1785437563535754000","user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000},{"item_id":2,"quantity":3,"price":2500}]}
```

A non-positive quantity is rejected:

```bash
curl -X PATCH localhost:8080/user/cart/items/2 \
  -d '{"user_id":1,"quantity":0}'
```

```
400 Bad Request
quantity must be positive
```

Other failures: `404 cart not found` when the user has no cart, `404 item not in cart` when the item isn't in it.

### DELETE — remove the item

```bash
curl -i -X DELETE localhost:8080/user/cart/items/2 \
  -d '{"user_id":1}'
```

```
HTTP/1.1 204 No Content
```

`204` carries no body. The cart afterwards:

```json
{"id":"cart_1785437563535754000","user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}]}
```

**Removing the last item deletes the whole cart** — a subsequent `GET /user/cart` reports an empty cart with a blank id rather than the stored one.

## Orders

### POST /user/orders — place the order

Turns the caller's cart into an order. Requires an `Idempotency-Key` header so a retry cannot charge twice.

**Missing key → 400**

```bash
curl -X POST localhost:8080/user/orders -d '{"user_id":1}'
```

```
400 Bad Request
missing Idempotency-Key header
```

**Placing the order → 201, and the cart is deleted**

```bash
curl -X POST localhost:8080/user/orders \
  -H 'Idempotency-Key: 9f1c-order-001' \
  -d '{"user_id":1}'
```

```json
{"id":1,"user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}],"total_price":120000,"status":"paid"}
```

**Retry with the same key → the saved response**

```bash
curl -X POST localhost:8080/user/orders \
  -H 'Idempotency-Key: 9f1c-order-001' \
  -d '{"user_id":1}'
```

```json
{"id":1,"user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}],"total_price":120000,"status":"paid"}
```

Identical response, `201`, **no second charge** — note the same order `id`. The cart no longer exists at this point, which is exactly why the cached response is consulted before the cart is looked up.

Confirm only one order was created:

```bash
curl localhost:8080/users/1/orders
```

```json
[{"id":1,"user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}],"total_price":120000,"status":"paid"}]
```

### Idempotency notes

- Records are cached for **24 hours**; an older record is treated as if the key were never used.
- Keys are scoped to `(user_id, key)`, so one user's key can never return another user's order.
- A failed payment (`402`) is cached too — retrying that key replays the `402`. Use a fresh key to attempt payment again.
- Payment is simulated and fails roughly 1 call in 3, with up to 4 attempts and exponential backoff, so `402` is reachable in practice.

### On returning 409 for a reused key with a different body

Not implemented, because this API's shape makes it unreachable. The request
body is `{"user_id":N}` and nothing else, and `user_id` is already part of the
cache key `(user_id, Idempotency-Key)`. Two requests carrying the same key but
a genuinely different body would therefore differ in `user_id` — which makes
them different cache keys, so they never collide.

The only way to trigger a conflict would be to hash the raw bytes, and then
`{"user_id":1}` and `{"user_id": 1}` would conflict over a single space —
a false positive rather than a real one. The check becomes worth adding as
soon as the body carries something outside the key, such as a shipping
address or a client-supplied order reference.

## Verifying Your Work

```bash
go test ./...
go vet ./...
gofmt -l .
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

## Project Structure

```
checkout-api/
├── main.go                    # HTTP server entry point
├── models/models.go           # Domain models (Item, LineItem, Order, Cart)
├── store/store.go             # In-memory storage + idempotency records
├── handlers/handlers.go       # HTTP handlers
├── handlers/requests.go       # Request types and their validation
├── handlers/routes.go         # Route table (method-aware ServeMux)
└── handlers/handlers_test.go  # Pre-written tests
```

## License

Internal — Xsolla School use only.
