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

## API Endpoints and Curl Examples

### GET /items

Returns all available items.

```bash
curl http://localhost:8080/items
```

### GET /items/{id}

Retrieves the details of a specific item.

```bash
curl http://localhost:8080/items/1
```

### GET /users/{id}/orders

Fetches the complete order history for a given user.

```bash
curl http://localhost:8080/users/1/orders
```

### POST /orders

Creates an order with mock payment processing.  Trigger the Missing Idempotency Key Error (400 Bad Request)

```bash
curl -v -X POST http://localhost:8080/orders -H "Content-Type: application/json" -d "{\"user_id\": 1, \"items\": [{\"item_id\": 2, \"quantity\": 1}]}"
```

### POST /user/cart

Creates a new shopping cart for the user and adds items.

```bash
curl -X POST http://localhost:8080/user/cart -H "Content-Type: application/json" -d "{\"user_id\": 1, \"items\": [{\"item_id\": 1, \"quantity\": 1}]}"
```

### GET /user/cart

Fetches the current active cart for a user.

```bash
curl http://localhost:8080/user/cart -H "X-User-ID: 1"
```

### PATCH /user/cart/items/{id}

Updates the quantity of an existing cart item.

```bash
curl -X PATCH http://localhost:8080/user/cart/items/1 -H "Content-Type: application/json" -d "{\"user_id\": 1, \"quantity\": 3}"
```

### DELETE /user/cart/items/{id}

Removes the specified item from the cart.

```bash
curl -v -X DELETE http://localhost:8080/user/cart/items/1 -H "Content-Type: application/json" -d "{\"user_id\": 1}"
```

### POST /orders (Idempotent)

Creates an order using an idempotency key to prevent duplicate charges.

```bash
curl -v -X POST http://localhost:8080/orders -H "Content-Type: application/json" -H "Idempotency-Key: test-key-123" -d "{\"user_id\": 1, \"items\": [{\"item_id\": 2, \"quantity\": 1}]}"
```

## Testing new features
## Public Routes
### Sign Up a New User:
```bash
C:\Windows\System32\curl.exe -X POST http://localhost:8080/signup -H "Content-Type: application/json" -d "{\"email\":\"test@xsolla.com\", \"password\":\"securepass123\"}"
```

### Log In (Copy the `jwt` from the response):
```bash
C:\Windows\System32\curl.exe -X POST http://localhost:8080/login -H "Content-Type: application/json" -d "{\"email\":\"test@xsolla.com\", \"password\":\"securepass123\"}"
```

### Get All Items:
```bash
C:\Windows\System32\curl.exe -X GET http://localhost:8080/items
```

### Get a Single Item:
```bash
C:\Windows\System32\curl.exe -X GET http://localhost:8080/items/1
```

## Protected Routes (Requires JWT)

_Remember to replace `YOUR_TOKEN_HERE` with your actual token string._

### Create a Cart and Add Items:
```bash
C:\Windows\System32\curl.exe -X POST http://localhost:8080/user/cart -H "Authorization: Bearer YOUR_TOKEN_HERE" -H "Content-Type: application/json" -d "{\"items\":[{\"item_id\":1, \"quantity\":2}]}"
```

### Get Your Cart:
```bash
C:\Windows\System32\curl.exe -X GET http://localhost:8080/user/cart -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### Update a Cart Item's Quantity:
```bash
C:\Windows\System32\curl.exe -X PATCH http://localhost:8080/user/cart/items/1 -H "Authorization: Bearer YOUR_TOKEN_HERE" -H "Content-Type: application/json" -d "{\"quantity\":5}"
```

### Delete an Item from the Cart:
```bash
C:\Windows\System32\curl.exe -X DELETE http://localhost:8080/user/cart/items/1 -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

### Create an Order: 
```bash
C:\Windows\System32\curl.exe -X POST http://localhost:8080/orders -H "Authorization: Bearer YOUR_TOKEN_HERE" -H "Idempotency-Key: my-unique-key-001" -H "Content-Type: application/json" -d "{\"line_items\":[{\"item_id\":1, \"quantity\":1}], \"total\":120000}"
```

## Testing Concurrency (Mutex & Idempotency)

`test_race.go`:

```go
package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	reqBody := `{"user_id": 1, "items": [{"item_id": 1, "quantity": 1}]}`
	url := "http://localhost:8080/orders"

	fmt.Println("Sending 2 concurrent requests with the exact same Idempotency Key...")

	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(requestID int) {
			defer wg.Done()

			req, _ := http.NewRequest("POST", url, strings.NewReader(reqBody))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Idempotency-Key", "test-mutex-123") 

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				fmt.Printf("Request %d failed: %v\n", requestID, err)
				return
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)
			fmt.Printf("Request %d result: [%s] %s\n", requestID, resp.Status, string(body))
		}(i)
	}

	wg.Wait()
	fmt.Println("Test complete.")
}
```

Open a second terminal window and run the test script:
```bash
go run test_race.go
```

### Expected Output:
Because the Mutex securely locks the in-memory store, one request will successfully process the order while the exact duplicate is immediately rejected to prevent double-charging.
```plaintext
Sending 2 concurrent requests with the exact same Idempotency Key...
Request 1 result: [409 Conflict] {"error":"request_in_progress"}
Request 2 result: [201 Created] {"order":{"id":1,"user_id":1,"items":[{"item_id":1,"quantity":1,"price":120000}],"total":120000,"status":"paid"},"payment":{"success":true,"transaction_id":"txn_1700000000000"}}
Test complete.
```

## Testing the Garbage Collector (Active Eviction)

The application features a background goroutine that sweeps the in-memory maps every 5 minutes to delete expired Shopping Carts (30-minute TTL) and Idempotency Records (24-hour TTL). 

1. In `store/store.go`, temporarily lower the TTL constants and the GC ticker:
   ```go
   const (
       CartTTL        = 10 * time.Second
       IdempotencyTTL = 10 * time.Second
   )
   // In startGarbageCollector(): 
   // ticker := time.NewTicker(3 * time.Second)
   ```
2. Start the server:
```bash
go run main.go
```

3. Create a new cart:
```bash
curl -X POST http://localhost:8080/user/cart -H "Content-Type: application/json" -d "{\"user_id\": 1, \"items\": [{\"item_id\": 1, \"quantity\": 1}]}"
```

4. Immediately fetch the cart to verify it exists:
```bash
curl http://localhost:8080/user/cart -H "X-User-ID: 1"
```
_(Expected: Returns the cart JSON with your items)._

5. Wait 15 seconds, then run the exact same fetch command again:
```bash
curl http://localhost:8080/user/cart -H "X-User-ID: 1"
```
_(Expected: Returns {"id":"","user_id":1,"items":[]} because the background sweeper has evicted the expired cart from memory)._

## Context Timeouts & Database Cancellation

To ensure the server remains highly available and doesn't exhaust its connection pool during heavy load or database degradation, all routes are wrapped in a global `WithTimeout` middleware. 

If a request takes longer than **3 seconds**, the Go server instantly cancels the request context. This cancellation signal is propagated directly down to the PostgreSQL driver, aggressively killing the hanging SQL query mid-execution.

### How to Test Context Cancellation

You can verify that the server successfully kills hanging database queries by artificially slowing down PostgreSQL using `pg_sleep`.

**1. Inject an artificial delay:**
Open `internal/storage/query.go` and temporarily modify the `GetItems` query to sleep for 5 seconds:
```go
func (q *Query) GetItems(ctx context.Context) (pgx.Rows, error) {
    // pg_sleep(5) forces the database to pause for 5 seconds
    return q.DBTX.Query(ctx, "SELECT pg_sleep(5), id, name, description, price, stock, created_at FROM items")
}
```

**2. Restart the server and trigger the route:**
Send a GET request to the items endpoint:
```bash
curl -i -X GET http://localhost:8080/items
```

**3. Verify the Expected Result:**
* The HTTP response will fail at exactly **3 seconds**, returning a `500 Internal Server Error`.
* In your server terminal logs, you will see the PostgreSQL engine actively killing the query: 
  `failed to run query on GetItems: ERROR: canceling statement due to user request`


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

## Project Structure

```
checkout-api/
├── api/
│   └── Xsolla School Auth Postman.json  # Postman API collection
├── cmd/
│   └── server/
│       └── main.go                     # Application entry point & bootstrap
├── environments/
│   └── dev/
│       └── .env                        # Local environment variables
├── internal/                           # Private application & domain logic
│   ├── jwt_validator/
│   │   └── validator.go                # JWT validation & auth middleware
│   ├── models/
│   │   └── models.go                   # Domain models (Item, LineItem, Order, Cart, User)
│   ├── proxy/                          # Proxy management logic
│   ├── services/
│   │   ├── cart_service.go             # Cart business logic
│   │   └── order_service.go            # Order processing & payment retry logic
│   ├── storage/
│   │   ├── cart_store.go               # Cart persistence operations
│   │   ├── idempotency_store.go        # Idempotency lock & response caching
│   │   ├── item_store.go               # Catalog item queries
│   │   ├── order_store.go              # Order creation & transactional queries
│   │   ├── postgres_store.go           # Pool initialization & background garbage collection
│   │   ├── query.go                    # Raw SQL query helpers
│   │   ├── store.go                    # In-memory data storage interface
│   │   └── user_store.go               # User authentication & refresh token management
│   ├── tools/                          # Helper tools & utility functions
│   └── transport/
│       ├── auth_handler.go             # Login & signup handlers
│       ├── cart_handler.go             # Shopping cart HTTP handlers
│       ├── handlers.go                 # Base Handler struct & helper functions
│       ├── handlers_test.go            # Unit tests for HTTP handlers
│       ├── item_handler.go             # Catalog item handlers
│       ├── order_handler.go            # Order creation & history handlers
│       ├── requests.go                 # Incoming HTTP request DTOs
│       ├── response.go                 # Outgoing HTTP response DTOs
│       └── router.go                   # HTTP route registration (ServeMux)
├── migrations/                         # SQL schema migration files
├── pkg/                                # Reusable public packages
│   ├── config/
│   └── server/
├── scripts/                            # Helper automation scripts
├── test/                               # Integration & E2E simulation scripts
│   ├── test_oversell.go                # Inventory concurrency test
│   └── test_redis.go                   # Cache integration test
├── .gitignore
├── go.mod
├── go.sum
└── README.md

```

## License

Internal — Xsolla School use only.
