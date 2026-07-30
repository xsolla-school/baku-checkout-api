# Checkout API — curl Test Examples

**Note:** generated with Claude (and proofread)
 
---

## 0. Setup — Cart Creation

```bash
curl -i -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{
        "user_id": 1,
        "items": [
          { "item_id": 1, "quantity": 2 },
          { "item_id": 2, "quantity": 1 }
        ]
      }'
```

Expected: `201 Created` with the new cart JSON.
 
---

## 1. PATCH /user/cart/items/{id} — update quantity

### 1a. Invalid quantity (<= 0) → 400

```bash
curl -i -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "quantity": 0}'
```

Expected: `400 Bad Request` — `quantity must be positive`.

### 1b. Successful update → updated cart JSON

```bash
curl -i -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "quantity": 3}'
```

Expected: `200 OK` with the cart JSON, `items[].quantity` for item `1` now `3`
(and `price` recalculated as `unit_price * 3`).

### 1c. Item not in cart → 404

```bash
curl -i -X PATCH http://localhost:8080/user/cart/items/9999 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "quantity": 3}'
```

Expected: `404 Not Found` — `item not in cart`.
 
---

## 2. DELETE /user/cart/items/{id} — remove item

### 2a. Remove one item, others remain → 204

```bash
curl -i -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1}'
```

Expected: `204 No Content`. Cart still exists with remaining item(s).

### 2b. Remove the last remaining item → cart deleted → 204

```bash
curl -i -X DELETE http://localhost:8080/user/cart/items/2 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1}'
```

Expected: `204 No Content`. Internally `DeleteUserCart` is called since
`len(cart.Items) == 0`.

Verify the cart is gone:

```bash
curl -i http://localhost:8080/user/cart \
  -H "X-User-ID: 1"
```

Expected: `200 OK` with an empty cart (`"id": ""`, `"items": []`), since
`GetUserCart` returns a synthesized empty cart when none exists.

### 2c. Item not in cart → 404

```bash
curl -i -X DELETE http://localhost:8080/user/cart/items/9999 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1}'
```

Expected: `404 Not Found` — `item not in cart`.

### 2d. Invalid/missing JSON body → 400

```bash
curl -i -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d 'not-json'
```

Expected: `400 Bad Request` — `invalid request body`.
 
---

## 3. POST /user/orders — place order (with idempotency)

### 3a. Missing Idempotency-Key → 400

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -d '{
        "user_id": 1,
        "items": [
          { "item_id": 1, "quantity": 2 }
        ]
      }'
```

Expected: `400 Bad Request` — `idempotency key is mandatory`.

### 3b. First order request (payment succeeds) → 201 + cart deleted

Items are taken directly from this body (no cart lookup):

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-key-abc123" \
  -d '{
        "user_id": 1,
        "items": [
          { "item_id": 1, "quantity": 2 }
        ]
      }'
```

Expected: `201 Created`, `Cache-Control: max-age=86400`, body contains
`order` + `payment` (with `"success": true`). `DeleteUserCart` is called
afterward for `user_id: 1` (harmless no-op if that user has no cart).

### 3c. Retry with the same Idempotency-Key + same body → cached response

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-key-abc123" \
  -d '{
        "user_id": 1,
        "items": [
          { "item_id": 1, "quantity": 2 }
        ]
      }'
```

Expected: `201 Created` with the **exact same** `order`/`payment` body as
3b (served from the in-memory `idempotencyOrders` cache), plus
`Cache-Control: max-age=86400` again. No new order is created.

### 3d. Same Idempotency-Key, different body → 409 Conflict (intended)

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-key-abc123" \
  -d '{
        "user_id": 1,
        "items": [
          { "item_id": 1, "quantity": 5 }
        ]
      }'
```

Expected: `409 Conflict` — `idempotency key reused on a different request` (same
key, quantity changed from `2` to `5`).

### 3e. Payment fails → 402

`mockProcessPayment` fails when the order total is `<= 0` or `>= 1000000`.
To force a failure, use a cart whose total lands in that range (e.g. an
item priced so a large quantity pushes the total to 1,000,000+), with a
fresh Idempotency-Key:

```bash
curl -i -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: order-key-fail-001" \
  -d '{
        "user_id": 1,
        "items": [
          { "item_id": 3, "quantity": 100000 }
        ]
      }'
```

Expected: `402 Payment Required`, body's `payment.success` is `false` and
`payment.error` is `"Payment declined"`. Note the cart is **not** deleted
in this case (only the success branch calls `DeleteUserCart`).
