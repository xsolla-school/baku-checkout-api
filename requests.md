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

# --- POST /user/cart ---

# Success: create cart with items
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"items":[{"item_id":1,"quantity":2},{"item_id":3,"quantity":1}]}'

# Error: duplicate cart (user 1 already has one from above)
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{"user_id":1,"items":[{"item_id":1,"quantity":1}]}'

# Error: empty cart
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{"user_id":2,"items":[]}'

# Error: item not found
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{"user_id":3,"items":[{"item_id":999,"quantity":1}]}'

# Error: invalid JSON body
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d 'not-json'

# Error: wrong method
curl -X PUT http://localhost:8080/user/cart

# --- GET /user/cart ---

# Success: existing cart
curl -X GET http://localhost:8080/user/cart \
  -H "X-User-ID: 1"

# Success: no cart — returns empty cart with empty id
curl -X GET http://localhost:8080/user/cart \
  -H "X-User-ID: 42"

# Error: missing header
curl -X GET http://localhost:8080/user/cart

# Error: invalid header value
curl -X GET http://localhost:8080/user/cart \
  -H "X-User-ID: abc"

# Error: wrong method
curl -X POST http://localhost:8080/user/cart

# UpdateUserCartItemsQuantity
