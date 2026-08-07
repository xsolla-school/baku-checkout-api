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

## Verifying Your Work

After implementing the handlers, run the pre-written tests:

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
└── handlers/handlers_test.go # Pre-written tests (run after implementing)
```
# E-Commerce REST API Service

A backend REST API service built with Go (Golang) and PostgreSQL. The application provides JWT authentication, item catalog management, user cart handling, and order processing.

---

## 🚀 Features

* **User Management (Auth):** Registration (`Sign Up`) and Bearer Token / JWT-based security.
* **Items:** Retrieve product lists, fetch by ID, filter by category, and sort by price (`sort`).
* **Cart:** View cart contents, add items, update quantities (`PATCH`), and remove items (`DELETE`).
* **Orders:** Create new orders based on cart items.

---

## 🛠️ Tech Stack

* **Language:** Go (Golang 1.20+)
* **Database:** PostgreSQL
* **Authentication:** JWT (JSON Web Token) / Bearer Token

---

## ⚙️ Setup and Installation

1. Clone the repository:
   ```bash
   git clone [https://github.com/your-username/your-repo-name.git](https://github.com/your-username/your-repo-name.git)
   cd your-repo-name
   ```

2. Configure environment variables (`.env`) or PostgreSQL connection settings.

3. Run the application:
   ```bash
   go run main.go
   ```

By default, the server runs on `http://localhost:8080`.

---

## 📚 API Documentation & cURL Commands

> **Note:** Cart and Order endpoints require the `Authorization: Bearer <YOUR_ACCESS_TOKEN>` header.

### 1. Authentication (Auth)

#### 🔹 Sign Up
```bash
curl -X POST http://localhost:8080/user/signup \
  -H "Content-Type: application/json" \
  -d '{
    "username": "abbasov",
    "password": "password123"
  }'
```

---

### 2. Items

#### 🔹 Get All Items
```bash
curl -X GET http://localhost:8080/items
```

#### 🔹 Get Item by ID
```bash
curl -X GET http://localhost:8080/items/1
```

#### 🔹 Filter & Sort Items
```bash
curl -X GET "http://localhost:8080/items?category=electronics&sort=price"
```

---

### 3. User Cart

#### 🔹 Get User Cart
```bash
curl -X GET http://localhost:8080/user/cart \
  -H "Authorization: Bearer <YOUR_ACCESS_TOKEN>"
```

#### 🔹 Add Item to Cart
```bash
curl -X POST http://localhost:8080/user/cart \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <YOUR_ACCESS_TOKEN>" \
  -d '{
    "items": [
      {
        "item_id": 1,
        "quantity": 1
      }
    ]
  }'
```

#### 🔹 Update Cart Item Quantity
```bash
curl -X PATCH http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <YOUR_ACCESS_TOKEN>" \
  -d '{
    "quantity": 9
  }'
```

#### 🔹 Delete Item from Cart
```bash
curl -X DELETE http://localhost:8080/user/cart/items/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <YOUR_ACCESS_TOKEN>"
```

---

### 4. Orders

#### 🔹 Create Order
```bash
curl -X POST http://localhost:8080/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <YOUR_ACCESS_TOKEN>" \
  -d '{
    "items": [
      {
        "item_id": 2,
        "quantity": 1
      }
    ]
  }'
```
## License

Internal — Xsolla School use only.
