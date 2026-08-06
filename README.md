# Checkout API

Xsolla School training project — a simplified checkout API built with Go.

Students build this service incrementally across lectures, starting from a basic HTTP server and evolving it into a production-ready system with persistence, authentication, observability, and more.

This iteration adds **JWT authentication** (access + refresh tokens) with an HTTP
middleware, refresh-token **rotation** stored in Redis, and switches every user-scoped
route from a forgeable `X-User-ID` header to identity derived from a signed JWT.

## Features

- **Two-token auth flow** — short-lived JWT access tokens (15 min) + revocable opaque
  refresh tokens (7 days).
- **HTTP middleware** — the JWT check is extracted into `auth.RequireAuth`; handlers
  read the verified user id from the request context.
- **Refresh token rotation** — every refresh invalidates the presented token, so a
  stolen refresh token is useless after one use.
- **Redis-backed storage** — refresh tokens (stored as SHA-256 hashes, keyed by hash,
  with TTL) and cart/item caching.
- **Idempotent order creation** — `Idempotency-Key` headers guarantee a POST
  `/user/orders` retry returns the original response.
- **Secure by default** — bcrypt password hashing, CSPRNG token bytes (`crypto/rand`),
  HMAC algorithm pinning on JWT verification.

## Prerequisites

- Go 1.25+
- Docker (PostgreSQL + Redis via `docker-compose.yml`)
- curl or Postman (for testing endpoints)
- A code editor (VS Code, GoLand, etc.)

## Quick Start

```bash
# 1. start PostgreSQL and Redis
docker compose up -d

# 2. install the migration tool + air (first time only)
make install

# 3. apply migrations (seeds the catalog and demo orders)
make migration-up

# 4. configure environment
cp .env.example .env   # then edit values if needed

# 5. run the server (either works)
go run ./cmd/api
# or with hot reload
air
```

The server starts on http://localhost:8080.

## Configuration

| Variable       | Description                            | Default                                                  |
| -------------- | -------------------------------------- | -------------------------------------------------------- |
| `POSTGRES_URL` | PostgreSQL connection string           | `postgresql://postgres:postgres@localhost:5432/postgres` |
| `REDIS_ADDR`   | Redis address                          | `localhost:6379`                                         |
| `JWT_SECRET`   | HMAC secret used to sign access tokens | `dev-secret-change-me` (change in production!)           |

## Project Structure

```
checkout-api/
├── cmd/api/main.go         # HTTP server entry point, routing + middleware wiring
├── cmd/race/main.go        # Stock-overcommit race demo (SELECT ... FOR UPDATE)
├── auth/                   # JWT signing/verification, refresh tokens, middleware
│   ├── auth.go
│   ├── jwt.go
│   ├── refresh.go
│   └── middleware.go
├── handlers/handlers.go    # HTTP route handlers
├── handlers/handlers_test.go
├── store/                  # Data access layer
│   ├── postgres_store.go
│   ├── redis_store.go      # caching + refresh-token storage
│   └── inmem_store.go
├── models/models.go        # Domain models (Item, LineItem, Order, Cart, User)
├── dto/dto.go              # Request/response payloads
├── migrations/             # SQL migrations (gomigrate)
├── docs/auth-flow.md       # Deep dive on the authentication flow
└── docker-compose.yml      # PostgreSQL + Redis
```

## Authentication overview

Every protected route expects an `Authorization: Bearer <access_token>` header. The
middleware verifies the JWT and injects the user id into the request context — handlers
no longer trust a `user_id` from the body or an `X-User-ID` header.

```
POST /signup   → create account
POST /login    → verify credentials → {access_token, refresh_token}
POST /auth/refresh → rotate refresh token → new pair

Protected (JWT required):
POST /user/cart        PATCH|DELETE /user/cart/items/{id}
GET  /user/cart        POST /user/orders
```

```bash
# grab a token pair once (see below), then reuse them:
export ACCESS="<access_token>"
export REFRESH="<refresh_token>"

curl http://localhost:8080/user/cart -H "Authorization: Bearer $ACCESS"
```

> Note: the legacy `X-User-ID` header and `user_id` fields in request bodies are no
> longer accepted anywhere. Identity always comes from the JWT.

---

# API Reference

All examples assume the server is running on `localhost:8080`. Replace the seeded
item ids with whatever your catalog returns via `GET /items`.

## POST /signup — create an account

```bash
curl -X POST http://localhost:8080/signup \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"s3cret","confirm_password":"s3cret"}'
```

Success — `201 Created`:

```json
{ "id": 1, "username": "alice", "created_at": "2026-08-06T11:30:00Z" }
```

Error cases:

```bash
# 400 — password and confirm_password do not match
curl -X POST http://localhost:8080/signup -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"s3cret","confirm_password":"nope"}'

# 400 — missing credentials
curl -X POST http://localhost:8080/signup -H "Content-Type: application/json" \
  -d '{"username":"","password":""}'

# 409 — username already taken (run the success case first)
curl -X POST http://localhost:8080/signup -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"s3cret","confirm_password":"s3cret"}'

# 400 — malformed JSON body
curl -X POST http://localhost:8080/signup -H "Content-Type: application/json" \
  -d '{not json}'

# 405 — wrong method
curl http://localhost:8080/signup
```

## POST /login — obtain a token pair

```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"s3cret"}'
```

Success — `200 OK`:

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxIiwiZXhwIjoxNzU1...",
  "refresh_token": "aZ9x2...43randombytes...",
  "token_type": "bearer",
  "expires_in": 900
}
```

Save both for the rest of the examples:

```bash
export ACCESS=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"s3cret"}' | jq -r .access_token)

export REFRESH=$(curl -s -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"s3cret"}' | jq -r .refresh_token)
```

Error cases:

```bash
# 401 — wrong password (body is empty on purpose, no user enumeration)
curl -X POST http://localhost:8080/login -H "Content-Type: application/json" \
  -d '{"username":"alice","password":"wrong"}'

# 401 — unknown user
curl -X POST http://localhost:8080/login -H "Content-Type: application/json" \
  -d '{"username":"ghost","password":"s3cret"}'

# 400 — missing fields
curl -X POST http://localhost:8080/login -H "Content-Type: application/json" -d '{}'

# 400 — malformed JSON
curl -X POST http://localhost:8080/login -H "Content-Type: application/json" -d 'nope'
```

## POST /auth/refresh — rotate the refresh token

Sends a new `access_token` **and** a new `refresh_token`. The token you present is
deleted from Redis (rotation), so reusing it afterwards returns `401`.

```bash
curl -X POST http://localhost:8080/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"'"$REFRESH"'"}'
```

Success — `200 OK` (same shape as login):

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "newRefreshToken...",
  "token_type": "bearer",
  "expires_in": 900
}
```

Error cases:

```bash
# 401 — expired, revoked, or already-reused (rotation) refresh token
curl -X POST http://localhost:8080/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"someOldOrForgedToken"}'

# 400 — missing refresh_token
curl -X POST http://localhost:8080/auth/refresh -H "Content-Type: application/json" -d '{}'

# 400 — malformed JSON
curl -X POST http://localhost:8080/auth/refresh -H "Content-Type: application/json" -d 'nope'
```

> Try it: call `/auth/refresh` with the same `REFRESH` twice. The first returns `200`,
> the second `401` — that's rotation doing its job.

## GET /items — list the catalog

```bash
curl http://localhost:8080/items
```

Success — `200 OK`:

```json
[
  {
    "id": 1,
    "name": "Xsolla T-Shirt",
    "description": "Classic cotton tee with Xsolla logo. Unisex fit.",
    "price": 2500,
    "stock": 120,
    "created_at": "2026-08-06T10:00:00Z",
    "updated_at": "2026-08-06T10:00:00Z"
  },
  {
    "id": 4,
    "name": "Mechanical Keyboard",
    "description": "Tenkeyless, Cherry MX Brown switches. USB-C.",
    "price": 18000,
    "stock": 18,
    "created_at": "2026-08-06T10:00:00Z",
    "updated_at": "2026-08-06T10:00:00Z"
  }
]
```

Error case:

```bash
# 405 — method not allowed
curl -X POST http://localhost:8080/items
```

## GET /items/{id} — get a single item

```bash
curl http://localhost:8080/items/1
```

Success — `200 OK`:

```json
{
  "id": 1,
  "name": "Xsolla T-Shirt",
  "description": "Classic cotton tee with Xsolla logo. Unisex fit.",
  "price": 2500,
  "stock": 120,
  "created_at": "2026-08-06T10:00:00Z",
  "updated_at": "2026-08-06T10:00:00Z"
}
```

Error cases:

```bash
# 404 — item not found
curl http://localhost:8080/items/999

# 400 — id is not a number
curl http://localhost:8080/items/abc

# 405 — method not allowed
curl -X DELETE http://localhost:8080/items/1
```

The following endpoints are **protected** — they all require:

```bash
-H "Authorization: Bearer $ACCESS"
```

---

## POST /user/cart — create a cart and add items

```bash
curl -X POST http://localhost:8080/user/cart \
  -H "Authorization: Bearer $ACCESS" \
  -H "Content-Type: application/json" \
  -d '{"items":[{"item_id":1,"quantity":2},{"item_id":3,"quantity":1}]}'
```

Success — `201 Created`:

```json
{
  "id": "cart_1755160000000000000",
  "user_id": 1,
  "items": [
    { "item_id": 1, "quantity": 2, "price": 2500 },
    { "item_id": 3, "quantity": 1, "price": 500 }
  ]
}
```

Error cases:

```bash
# 401 — missing / invalid / expired token
curl -X POST http://localhost:8080/user/cart -H "Content-Type: application/json" \
  -d '{"items":[{"item_id":1,"quantity":1}]}'

# 409 — a cart already exists for this user (run the success case first)
curl -X POST http://localhost:8080/user/cart \
  -H "Authorization: Bearer $ACCESS" -H "Content-Type: application/json" \
  -d '{"items":[{"item_id":1,"quantity":1}]}'

# 400 — empty items list
curl -X POST http://localhost:8080/user/cart \
  -H "Authorization: Bearer $ACCESS" -H "Content-Type: application/json" \
  -d '{"items":[]}'

# 400 — references a non-existent item
curl -X POST http://localhost:8080/user/cart \
  -H "Authorization: Bearer $ACCESS" -H "Content-Type: application/json" \
  -d '{"items":[{"item_id":999,"quantity":1}]}'

# 400 — malformed JSON
curl -X POST http://localhost:8080/user/cart \
  -H "Authorization: Bearer $ACCESS" -H "Content-Type: application/json" -d '{}'
```

## GET /user/cart — fetch the current user's cart

```bash
curl http://localhost:8080/user/cart -H "Authorization: Bearer $ACCESS"
```

Success — `200 OK`. If the user has never created a cart, you still get `200` with an
empty cart:

```json
{ "id": "", "user_id": 1, "items": [] }
```

Error case:

```bash
# 401 — token missing
curl http://localhost:8080/user/cart
```

## PATCH /user/cart/items/{id} — update item quantity

```bash
curl -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Authorization: Bearer $ACCESS" \
  -H "Content-Type: application/json" \
  -d '{"quantity":5}'
```

Success — `200 OK` with the updated cart:

```json
{
  "id": "cart_1755160000000000000",
  "user_id": 1,
  "items": [
    { "item_id": 1, "quantity": 5, "price": 2500 },
    { "item_id": 3, "quantity": 1, "price": 500 }
  ]
}
```

Error cases:

```bash
# 400 — quantity must be positive
curl -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Authorization: Bearer $ACCESS" -H "Content-Type: application/json" \
  -d '{"quantity":0}'

# 400 — item id is not a number
curl -X PATCH http://localhost:8080/user/cart/items/abc \
  -H "Authorization: Bearer $ACCESS" -H "Content-Type: application/json" \
  -d '{"quantity":2}'

# 401 — token missing
curl -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" -d '{"quantity":2}'

# 200 — item not in this user's cart (status 200 with a message, not an error)
curl -X PATCH http://localhost:8080/user/cart/items/7 \
  -H "Authorization: Bearer $ACCESS" -H "Content-Type: application/json" \
  -d '{"quantity":2}'
# → {"message":"item not found in cart or cart does not exist for this user"}
```

## DELETE /user/cart/items/{id} — remove an item from the cart

```bash
curl -X DELETE http://localhost:8080/user/cart/items/3 \
  -H "Authorization: Bearer $ACCESS"
```

Success — `204 No Content` (no body). If this leaves the cart empty, the cart itself
is deleted and the `204` is still returned.

```bash
# 400 — item id is not a number
curl -X DELETE http://localhost:8080/user/cart/items/abc \
  -H "Authorization: Bearer $ACCESS"

# 401 — token missing
curl -X DELETE http://localhost:8080/user/cart/items/1

# 200 — item not in the cart (again, status 200 + message, not an error)
curl -X DELETE http://localhost:8080/user/cart/items/42 \
  -H "Authorization: Bearer $ACCESS"
# → {"message":"item not found in cart or cart does not exist for this user"}
```

## POST /user/orders — create an order from the cart (idempotent)

Requires the **`Idempotency-Key`** header. The same key replayed within 24 hours
returns the exact stored response instead of creating a second order.

```bash
curl -X POST http://localhost:8080/user/orders \
  -H "Authorization: Bearer $ACCESS" \
  -H "Idempotency-Key: order-2026-08-06-1" \
  -H "Content-Type: application/json" \
  -d '{}'
```

Success — `201 Created`. The order is placed (paid), and the cart is deleted:

```json
{
  "order": {
    "id": 32,
    "user_id": 1,
    "items": [
      { "item_id": 1, "quantity": 5, "price": 2500 },
      { "item_id": 3, "quantity": 1, "price": 500 }
    ],
    "total": 13000,
    "status": "paid"
  },
  "payment": {
    "success": true,
    "transaction_id": "txn_1755160000000000000"
  }
}
```

Replaying the exact same request with the same `Idempotency-Key` returns the cached
`201` response with the same `order.id` — the order is **not** created twice:

```bash
curl -X POST http://localhost:8080/user/orders \
  -H "Authorization: Bearer $ACCESS" \
  -H "Idempotency-Key: order-2026-08-06-1" \
  -H "Content-Type: application/json" -d '{}'
```

Error cases:

```bash
# 400 — Idempotency-Key header is required
curl -X POST http://localhost:8080/user/orders \
  -H "Authorization: Bearer $ACCESS" -H "Content-Type: application/json" -d '{}'

# 401 — token missing
curl -X POST http://localhost:8080/user/orders \
  -H "Idempotency-Key: order-x" -H "Content-Type: application/json" -d '{}'

# 200 — no cart exists for this user yet (not an error)
curl -X POST http://localhost:8080/user/orders \
  -H "Authorization: Bearer $ACCESS" -H "Idempotency-Key: order-x" \
  -H "Content-Type: application/json" -d '{}'
# → {"message":"no cart exists for this user"}

# 400 — cart is empty (create a cart, then remove every item first)
curl -X POST http://localhost:8080/user/orders \
  -H "Authorization: Bearer $ACCESS" -H "Idempotency-Key: order-x" \
  -H "Content-Type: application/json" -d '{}'
```

Triggering a **payment failure** (`402 Payment Required`): the mock payment provider
rejects totals ≥ 1,000,000 cents. Put a huge quantity in the cart first:

```bash
# a keyboard is 18000 cents; 60 × 18000 = 1,080,000 ≥ 1,000,000 → payment declines
curl -X POST http://localhost:8080/user/cart \
  -H "Authorization: Bearer $ACCESS" -H "Content-Type: application/json" \
  -d '{"items":[{"item_id":4,"quantity":60}]}'

curl -X POST http://localhost:8080/user/orders \
  -H "Authorization: Bearer $ACCESS" -H "Idempotency-Key: order-pay-fail-1" \
  -H "Content-Type: application/json" -d '{}'
```

`402 Payment Required`:

```json
{
  "order": {
    "id": 33,
    "user_id": 1,
    "items": [{ "item_id": 4, "quantity": 60, "price": 18000 }],
    "total": 1080000,
    "status": "failed"
  },
  "payment": {
    "success": false,
    "error": "Payment declined"
  }
}
```

> Note: `POST /orders` (a standalone order endpoint that skips the cart) still exists
> in the handler source but is **not wired to any route** in `cmd/api/main.go`. The
> active order endpoint is `POST /user/orders` above.

---

## HTTP status codes used

| Code | Meaning                                                         |
| ---- | --------------------------------------------------------------- |
| 200  | Success (including "no cart"/"item not found in cart" messages) |
| 201  | Created (user, cart, order)                                     |
| 204  | Deleted (cart item removed)                                     |
| 400  | Invalid request — malformed JSON, missing fields, bad path/ids  |
| 401  | Missing/invalid/expired JWT or refresh token                    |
| 402  | Payment declined by the mock provider                           |
| 404  | Item not found                                                  |
| 405  | Method not allowed for the route                                |
| 409  | Conflict (username taken, cart already exists)                  |
| 500  | Server error (DB/Redis failure)                                 |

## Running Tests

```bash
go test -v ./handlers/
# or all packages
go test -v ./...
```

The handler tests exercise the real `auth.RequireAuth` middleware with signed tokens.

## Branch Guide

Each lecture has two branches:

| Branch                     | Purpose                                                                                        |
| -------------------------- | ---------------------------------------------------------------------------------------------- |
| `week-XX/lecture-XX`       | **Starter** — scaffold with TODOs and pre-written tests. Fork from here at the start of class. |
| `week-XX/lecture-XX-final` | **Final** — completed code matching the lecture. Compare your work against this.               |

### Available Branches

- `week-01/lecture-01` — Intro to HTTP and JSON APIs (starter)
- `week-01/lecture-01-final` — Intro to HTTP and JSON APIs (completed)

## License

Internal — Xsolla School use only.
