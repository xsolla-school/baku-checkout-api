# Checkout API
Xsolla School training project — a simplified checkout API built with Go and PostgreSQL.
## Prerequisites
- Go 1.21+
- PostgreSQL
- Redis (for NoSQL demo)
- curl or Postman
## Quick Start
```bash
go run main.go
The server starts on http://localhost:8080.

Project Structure


checkout-api/
├── main.go
├── models/models.go
├── store/
│   ├── store.go
│   ├── postgres_store.go
│   └── inmem_store.go
├── handlers/
│   ├── handlers.go
│   └── handlers_test.go
├── nosql/
│   └── redis_demo.go
├── race_test.go
│ 
└── migrations/
API Endpoints
Items
bash


curl http://localhost:8080/items
curl "http://localhost:8080/items?category=electronics&sort=price"
curl http://localhost:8080/items/1
Auth
bash


curl -X POST http://localhost:8080/signup \
  -H "Content-Type: application/json" \
  -d '{"username": "alice", "password": "secret"}'
Users
bash


curl http://localhost:8080/users
curl http://localhost:8080/users/1
Cart
bash


curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "items": [{"item_id": 1, "quantity": 2}]}'
curl -H "X-User-ID: 1" http://localhost:8080/user/cart
curl -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "quantity": 3}'
curl -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1}'
Orders
bash


curl http://localhost:8080/orders
curl http://localhost:8080/users/1/orders
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: key-abc-123" \
  -d '{"user_id": 1}'
# Retry with same key — returns cached response
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: key-abc-123" \
  -d '{"user_id": 1}'
# Missing Idempotency-Key → 400
curl -X POST http://localhost:8080/user/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1}'
Running Tests
bash


go test -v ./handlers/
Migrations
bash


migrate -database "postgresql://postgres:12345@localhost:5432/Checkout_Api" -path migrations up
migrate -database "postgresql://postgres:12345@localhost:5432/Checkout_Api" -path migrations down 1
Race Condition Demo
Sets stock to 1, fires two goroutines simultaneously. Only one should succeed.

bash


go run cmd/race/main.go
License
Internal — Xsolla School use only.