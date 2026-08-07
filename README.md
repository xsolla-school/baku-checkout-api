# Checkout API

Xsolla School training project — a simplified checkout API built with Go.

Students build this service incrementally across lectures, starting from a basic HTTP server and evolving it into a production-ready system with persistence, authentication, observability, and more.

## Prerequisites

- Go 1.21+
- curl or Postman (for testing endpoints)
- A code editor (VS Code, GoLand, etc.)

## Quick Start

```bash
go run main.go
```

The server starts on http://localhost:8080.

## API Endpoints

### GET /items

Returns all available items.

```bash
curl http://localhost:8080/items
```

### POST /orders

Creates an order with mock payment processing.

```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": 1, "items": [{"item_id": 1, "quantity": 2}]}'
```

## Running Tests

```bash
go test -v ./handlers/
```

## Branch Guide

Each lecture has two branches:

| Branch | Purpose |
|--------|---------|
| `week-XX/lecture-XX` | **Starter** — scaffold with TODOs and pre-written tests. Fork from here at the start of class. |
| `week-XX/lecture-XX-final` | **Final** — completed code matching the lecture. Compare your work against this. |

### Available Branches

- `week-01/lecture-01` — Intro to HTTP and JSON APIs (starter)
- `week-01/lecture-01-final` — Intro to HTTP and JSON APIs (completed)

## Project Structure (Week 1)

```
checkout-api/
├── main.go                  # HTTP server entry point
├── models/models.go         # Domain models (Item, LineItem, Order)
├── store/store.go           # In-memory data storage
├── handlers/handlers.go     # HTTP route handlers
└── handlers/handlers_test.go # Table-driven handler tests
```

## Useful Commands

### Create a migration

```bash
migrate create -ext sql -dir db/migrations -seq create_items_table
```

### Run migrations

```bash
go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@latest

migrate -database "$DATABASE_URL" -path db/migrations up
```

### Roll back one migration

```bash
migrate -database "$DATABASE_URL" -path db/migrations down 1
```

### Check PostgreSQL

```bash
psql -U postgres -d xsolla_ecommerce
```

### Seed Data to PostgreSQL

```bash
psql xsolla_ecommerce < db/seeds/items.sql
```

### Signup
should get status code: 200
```curl
curl --location 'localhost:8080/auth/signup' --header 'Content-Type: text/plain' --data-raw '{"email":"eren@example.com","password":"1234"}'
```

### Login
should get status code: 200 response body: access_token and refresh_token
```curl
curl --location 'localhost:8080/auth/login' --header 'Content-Type: application/json' --data-raw '{"email":"eren@example.com","password":"1234"}'
```

### Refresh token
should get status code: 200 response body: access_token and refresh_token
```curl
curl --location 'localhost:8080/token' --header 'Content-Type: application/json' --data '{"refresh_token":"JY-jnzwRBAos6gLT-IGdp3g4PkL4CYo_r6kjuY3-ogY="}'
```

## License
Internal — Xsolla School use only.
