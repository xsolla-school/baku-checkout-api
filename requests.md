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
