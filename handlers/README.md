# Checkout API Testing

Base URL:

```text
http://localhost:8080
```

---

# 1. Update item quantity

**PATCH** `/user/cart/items/{id}`

Updates the quantity of an item in the user's cart.

## Successful request

```bash
curl -X PATCH http://localhost:8080/user/cart/items/1 -H "Content-Type: application/json" -d '{"user_id": 1, "quantity": 3}'
```

Expected:

- **200 OK**
- Returns the updated cart JSON.


---

# 2. Remove item from cart

**DELETE** `/user/cart/items/{id}`

Removes an item from the user's cart.

## Successful request

```bash
curl -X DELETE http://localhost:8080/user/cart/items/3 -H "Content-Type: application/json" -d "{"user_id": 1}"
```

Expected:

- **204 No Content**

If the removed item was the last one in the cart, the entire cart is deleted.

---

# 3. Place an order

**POST** `/user/orders`

Creates an order from the user's cart.

Requires the `Idempotency-Key` header.

---

## Successful request

```bash
curl -X POST http://localhost:8080/user/orders -H "Content-Type: application/json" -H "X-Idempotency-Key: order-12345" -H "X-User-ID: 3"
```

Expected:

- **201 Created**
- Cart is deleted after successful payment.

---

## Retry with the same Idempotency-Key

Repeat the exact same request:

```bash
curl -X POST http://localhost:8080/user/orders -H "Content-Type: application/json" -H "X-Idempotency-Key: order-12345" -H "X-User-ID: 2"

```

Expected:

- Returns the **same cached response**
- The response is reused for up to **24 hours**

---

## Missing Idempotency-Key

```bash
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": 1
  }'
```

Expected:

- **400 Bad Request**
