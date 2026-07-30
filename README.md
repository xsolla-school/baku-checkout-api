# Checkout API

A simplified e-commerce checkout REST API built with Go as part of the **Xsolla School** training program.

Created for [Xsolla](https://xsolla.com) and [Xsolla School](https://school.xsolla.com) educational purposes.

---

## Quick Start

```bash
go run main.go
```

Server starts on **http://localhost:8080**.

## Run Tests

```bash
go test -v ./handlers/
```

---

## Project Structure

```
checkout-api/
├── main.go                       # Entry point, route registration
├── handlers/handlers.go          # HTTP handlers
├── handlers/handlers_test.go     # Tests
├── store/store.go                # In-memory data store
├── models/models.go              # Domain models
├── dto/dto.go                    # Request DTOs
└── middleware/cors.go            # CORS middleware
```

## API Reference

### Items

#### `GET /items` — List all items

Query params: `category`, `sort` (fieldname)

```bash
# All items
curl http://localhost:8080/items

# Filtered by category
curl "http://localhost:8080/items?category=Electronics"

# Sorted by price
curl "http://localhost:8080/items?sort=price"

# Error: wrong method
curl -X POST http://localhost:8080/items
# → 405 Method Not Allowed
```

#### `GET /items/{id}` — Get item by ID

```bash
# Success
curl http://localhost:8080/items/1

# Error: invalid ID
curl http://localhost:8080/items/abc
# → 400 Bad Request

# Error: not found
curl http://localhost:8080/items/999
# → 404 Not Found

# Error: wrong method
curl -X DELETE http://localhost:8080/items/1
# → 405 Method Not Allowed
```

### Cart

### Cart

#### `POST /user/cart` — Create cart with items

```bash
# Success
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"items":[{"item_id":1,"quantity":2},{"item_id":3,"quantity":1}]}'
# → 201 Created

# Error: cart already exists (user 1 already has one)
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"items":[{"item_id":1,"quantity":1}]}'
# → 409 Conflict: cart already exists

# Error: empty items
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{"user_id":2,"items":[]}'
# → 400 Bad Request: can't create empty cart

# Error: item not found
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{"user_id":3,"items":[{"item_id":999,"quantity":1}]}'
# → 400 Bad Request: Item 999 not found

# Error: invalid JSON
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d 'not-json'
# → 400 Bad Request: invalid request body
```

#### `GET /user/cart` — Get user's cart

```bash
# Success
curl -H "X-User-ID: 1" http://localhost:8080/user/cart
# → 200 OK

# Success: no cart exists (returns empty cart)
curl -H "X-User-ID: 42" http://localhost:8080/user/cart
# → 200 OK (empty items)

# Error: missing X-User-ID header
curl http://localhost:8080/user/cart
# → 400 Bad Request: missing X-User-ID header

# Error: invalid X-User-ID value
curl -H "X-User-ID: abc" http://localhost:8080/user/cart
# → 400 Bad Request: invalid X-User-ID header
```

#### `PATCH /user/cart/items/{id}` — Update/add item quantity in cart

```bash
# Success: update quantity (or append if new item)
curl -X PATCH http://localhost:8080/user/cart/items/2 \
  -H "X-User-ID: 1" \
  -H "Content-Type: application/json" \
  -d '{"quantity":5}'
# → 201 Created

# Error: invalid quantity (≤ 0)
curl -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "X-User-ID: 1" \
  -H "Content-Type: application/json" \
  -d '{"quantity":0}'
# → 400 Bad Request: invalid quantity

# Error: item not found in catalog
curl -X PATCH http://localhost:8080/user/cart/items/999 \
  -H "X-User-ID: 1" \
  -H "Content-Type: application/json" \
  -d '{"quantity":1}'
# → 400 Bad Request: Item 999 not found

# Error: no cart exists for user
curl -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "X-User-ID: 99" \
  -H "Content-Type: application/json" \
  -d '{"quantity":1}'
# → 400 Bad Request: cart does not exist

# Error: invalid item ID in URL
curl -X PATCH http://localhost:8080/user/cart/items/abc \
  -H "X-User-ID: 1" \
  -H "Content-Type: application/json" \
  -d '{"quantity":1}'
# → 400 Bad Request: invalid item ID
```

#### `DELETE /user/cart/items/{id}` — Remove item from cart

```bash
# Success
curl -X DELETE http://localhost:8080/user/cart/items/2 \
  -H "X-User-ID: 1"
# → 204 No Content

# Error: item not in cart
curl -X DELETE http://localhost:8080/user/cart/items/999 \
  -H "X-User-ID: 1"
# → 400 Bad Request: Item 999 is not in cart

# Error: no cart exists for user
curl -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "X-User-ID: 99"
# → 400 Bad Request: cart does not exist

# Error: invalid item ID in URL
curl -X DELETE http://localhost:8080/user/cart/items/abc \
  -H "X-User-ID: 1"
# → 400 Bad Request: invalid item ID
```

### Orders

#### `POST /user/orders` — Create order (checkout, idempotent)

Requires `Idempotency-Key` header. Payment is simulated (50% fail rate, 3 retries with backoff).

```bash
# Success
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: unique-key-1" \
  -d '{"user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}],"total":120000,"status":"paid"}'
# → 201 Created (or 402 Payment Required if payment fails)

# Idempotency: same key + same body returns cached response
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: unique-key-1" \
  -d '{"user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}],"total":120000,"status":"paid"}'

# Error: missing Idempotency-Key header
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}],"total":120000,"status":"paid"}'
# → 400 Bad Request: missing Idempotency-Key header

# Error: same key, different body
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: unique-key-1" \
  -d '{"user_id":1,"items":[{"item_id":2,"quantity":1,"price":2500}],"total":2500,"status":"paid"}'
# → 409 Conflict: idempotency key mismatch

# Error: item not found
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: unique-key-2" \
  -d '{"user_id":1,"items":[{"item_id":999,"quantity":1,"price":100}],"total":100,"status":"paid"}'
# → 400 Bad Request: not found

# Error: wrong method
curl http://localhost:8080/user/orders
# → 405 Method Not Allowed
```

#### `GET /users/{id}/orders` — List user orders

```bash
# Success (may be empty)
curl http://localhost:8080/users/1/orders
# → 200 OK

# Error: invalid user ID
curl http://localhost:8080/users/abc/orders
# → 400 Bad Request: Invalid user ID

# Error: invalid path
curl http://localhost:8080/users/1/cart
# → 404 page not found
```

---

## License

Internal — Xsolla School use only.
