# Checkout API

## Running the server

```bash
go run main.go
```

The server starts on:

```
http://localhost:8081
```

---

# API Examples

## Get all items

```bash
curl "http://localhost:8081/items"
```

### Filter and sort items

```bash
curl "http://localhost:8081/items?category=Electronics&sort=price"
```

---

## Get item by ID

```bash
curl "http://localhost:8081/items/1"
```

---

## Create Cart

```bash
curl -X POST http://localhost:8081/user/cart \
-H "Content-Type: application/json" \
-d '{
  "user_id":100,
  "items":[
    {
      "item_id":5,
      "quantity":10
    },
    {
      "item_id":5,
      "quantity":20
    }
  ]
}'
```

---

## Get User Cart

```bash
curl http://localhost:8081/user/cart \
-H "X-User-ID: 100"
```

---

## Update Cart Item Quantity (PATCH)

```bash
curl -X PATCH http://localhost:8081/user/cart/items/4 \
-H "Content-Type: application/json" \
-d '{
  "user_id":100,
  "quantity":15
}'
```

Expected response:

* **200 OK** – updated cart JSON

---

## Delete Cart Item (DELETE)

```bash
curl -X DELETE http://localhost:8081/user/cart/item/1 \
-H "Content-Type: application/json" \
-d '{
  "user_id":100
}'
```

Expected response:

* **204 No Content**

---

## Place Order

```bash
curl -X POST http://localhost:8081/user/orders \
-H "User-ID: 100" \
-H "Idempotency-Key: order-123" \
-d ''
```

Expected response:

* **201 Created**
* Order is created.
* User cart is deleted after successful payment.

---

## Retry the Same Order (Idempotency)

Repeat the same request using the **same Idempotency-Key**.

```bash
curl -X POST http://localhost:8081/user/orders \
-H "User-ID: 100" \
-H "Idempotency-Key: order-123" \
-d ''
```

Expected response:

* Cached response is returned.
* A duplicate order is **not** created.

---

## Missing Idempotency Key

```bash
curl -X POST http://localhost:8081/user/orders \
-H "User-ID: 100" \
-d ''
```

Expected response:

* **400 Bad Request**

---

## Get User Orders

```bash
curl http://localhost:8081/user/100/orders
```

---

## Create Order (Direct)

```bash
curl -X POST http://localhost:8081/orders \
-H "Content-Type: application/json" \
-d '{
  "user_id":100,
  "items":[
    {
      "item_id":4,
      "quantity":15
    }
  ]
}'
```
