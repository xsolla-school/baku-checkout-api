```bash
curl -X POST http://localhost:8080/orders \
 -H "Content-Type: application/json" \
 -d '{
"user_id": 1,
"items": [
{
"item_id": 1,
"quantity": 2,
"price": 1500
},
{
"item_id": 3,
"quantity": 1,
"price": 2500
}
],
"total": 5500,
"status": "pending"
}'
```

# --- POST /user/cart ---

# Success: create cart with items
```bash
curl -X POST http://localhost:8080/user/cart \
 -H "Content-Type: application/json" \
 -d '{"user_id":1,"items":[{"item_id":1,"quantity":2},{"item_id":3,"quantity":1}]}'
```

# Error: duplicate cart (user 1 already has one from above)
```bash
curl -X POST http://localhost:8080/user/cart \
 -H "Content-Type: application/json" \
 -d '{"user_id":1,"items":[{"item_id":1,"quantity":1}]}'
```

# Error: empty cart
```bash
curl -X POST http://localhost:8080/user/cart \
 -H "Content-Type: application/json" \
 -d '{"user_id":2,"items":[]}'
```

# Error: item not found
```bash
curl -X POST http://localhost:8080/user/cart \
 -H "Content-Type: application/json" \
 -d '{"user_id":3,"items":[{"item_id":999,"quantity":1}]}'
```

# Error: invalid JSON body
```bash
curl -X POST http://localhost:8080/user/cart \
 -H "Content-Type: application/json" \
 -d 'not-json'
```

# Error: wrong method
```bash
curl -X PUT http://localhost:8080/user/cart
```

# --- GET /user/cart ---

# Success: existing cart
```bash
curl -X GET http://localhost:8080/user/cart \
 -H "X-User-ID: 1"
```

# Success: no cart — returns empty cart with empty id
```bash
curl -X GET http://localhost:8080/user/cart \
 -H "X-User-ID: 42"
```

# Error: missing header
```bash
curl -X GET http://localhost:8080/user/cart
```

# Error: invalid header value
```bash
curl -X GET http://localhost:8080/user/cart \
 -H "X-User-ID: abc"
```

# Error: wrong method
```bash
curl -X POST http://localhost:8080/user/cart
```

# --- PATCH /user/cart/items/{id} ---

# Success: update item quantity (or add if not in cart)
```bash
curl -X PATCH http://localhost:8080/user/cart/items/2 \
 -H "X-User-ID: 1" \
 -H "Content-Type: application/json" \
 -d '{"quantity":5}'
```

# Error: invalid quantity
```bash
curl -X PATCH http://localhost:8080/user/cart/items/1 \
 -H "X-User-ID: 1" \
 -H "Content-Type: application/json" \
 -d '{"quantity":0}'
```

# Error: item not found
```bash
curl -X PATCH http://localhost:8080/user/cart/items/999 \
 -H "X-User-ID: 1" \
 -H "Content-Type: application/json" \
 -d '{"quantity":1}'
```

# --- DELETE /user/cart/items/{id} ---

# Success: remove item from cart (returns 204 No Content)
```bash
curl -X DELETE http://localhost:8080/user/cart/items/2 \
 -H "X-User-ID: 1" \
 -v
```

# Error: item not in cart
```bash
curl -X DELETE http://localhost:8080/user/cart/items/999 \
 -H "X-User-ID: 1"
```

# --- POST /user/orders ---

# Success: place order with idempotency key
```bash
curl -X POST http://localhost:8080/user/orders \
 -H "Content-Type: application/json" \
 -H "Idempotency-Key: my-unique-key-1" \
 -d '{"user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}],"total":120000,"status":"paid"}'
```

# Retry with the same key — returns the cached response
```bash
curl -X POST http://localhost:8080/user/orders \
 -H "Content-Type: application/json" \
 -H "Idempotency-Key: my-unique-key-1" \
 -d '{"user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}],"total":120000,"status":"paid"}'
```

# Error: missing Idempotency-Key header (400)
```bash
curl -X POST http://localhost:8080/user/orders \
 -H "Content-Type: application/json" \
 -d '{"user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}],"total":120000,"status":"paid"}'
```
