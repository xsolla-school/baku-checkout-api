# API cURL Examples

Note: this file was created by Claude (but checked manually)

Assumes the server is running locally on `http://localhost:8080` and the store is seeded with 9 items (IDs 1–9).

---

## 1. GET /items — list all items

```bash
curl -s http://localhost:8080/items
```

### GET /items/{id} — retrieve a single item

```bash
# Existing item
curl -s http://localhost:8080/items/3

# Non-existent item -> 404
curl -i http://localhost:8080/items/99
```

### POST /orders — create an order

```bash
curl -s -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{
        "user_id": 1,
        "items": [
          { "item_id": 2, "quantity": 3 },
          { "item_id": 5, "quantity": 1 }
        ]
      }'
```

Error cases:

```bash
# Item does not exist -> 400
curl -i -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "items": [{"item_id": 99, "quantity": 1}]}'

# Invalid quantity -> 400
curl -i -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "items": [{"item_id": 2, "quantity": 0}]}'

# Insufficient stock -> 409
curl -i -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "items": [{"item_id": 2, "quantity": 10000}]}'
```

---

## 2. GET /users/{id}/orders — order history

```bash
curl -s http://localhost:8080/users/1/orders
```

```bash
# Invalid user id path segment -> 400
curl -i http://localhost:8080/users/abc/orders
```

Create a couple of orders first, then verify they show up in the history:

```bash
curl -s -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 4, "items": [{"item_id": 1, "quantity": 2}]}'

curl -s -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 4, "items": [{"item_id": 7, "quantity": 1}]}'

curl -s http://localhost:8080/users/4/orders
```

---

## 3. Retry logic with exponential backoff

`makeMockPayment` fails ~50% of the time. The handler retries with backoff delays of 100ms, 200ms, 400ms, 800ms, 1600ms until it succeeds or runs out of attempts. This isn't parameterized over the API, so it's exercised indirectly — fire off repeated orders and observe the response status/latency:

```bash
for i in {1..5}; do
  time curl -s -o /dev/null -w "attempt $i -> HTTP %{http_code}\n" \
    -X POST http://localhost:8080/orders \
    -H "Content-Type: application/json" \
    -d '{"user_id": 1, "items": [{"item_id": 1, "quantity": 1}]}'
done
```

A `201 Created` means payment succeeded (immediately or after retries); a `402 Payment Required` means every retry in the backoff window failed. Slower responses correspond to more retries having been attempted.

---

## 4. Query parameters & caching on GET /items

```bash
# Filter by category
curl -s "http://localhost:8080/items?category=electronics"

# Sort by price (descending, per current implementation)
curl -s "http://localhost:8080/items?sort=price"

# Combine both
curl -s "http://localhost:8080/items?category=electronics&sort=price"

# Inspect the Cache-Control header
curl -sI http://localhost:8080/items | grep -i cache-control
```

Expected header:

```
Cache-Control: public, max-age=300, must-revalidate
```
