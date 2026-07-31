Checkout API Service
A Go-based RESTful checkout backend featuring in-memory state management, sliding window Cart TTL (Aging), strict Idempotency Key conflict detection, and mock payment handling.

Architecture and Business Logic
1. Cart TTL (Inactivity Expiration)
   30-Minute Sliding Window: Carts track user activity via an UpdatedAt timestamp (time.Time).

State Reset: Whenever a user hasn't modified or checked out their cart for over 30 minutes, the server deletes the cart state from memory (delete(store.Carts, userID)).

Clock Refresh: Any cart mutation (PATCH, DELETE) or order attempt updates the UpdatedAt field to time.Now(), extending the cart's lifetime by another 30 minutes.

2. Idempotency Key Control (POST /user/orders)
   Duplicate Prevention: Prevents double-charging or generating duplicate orders on network retries.

Payload Mismatch Conflict (409 Conflict): If a request arrives with an existing Idempotency-Key but a different body payload, the API rejects it with 409 Conflict.

Cached Response (X-Cache-Hit): Re-sending an identical payload with an existing key bypasses business logic/payment processing and returns the stored HTTP status code and response body from cache.

24-Hour Expiration: Cached idempotency keys automatically expire after 24 hours.

Core Request Flows
Shopping Cart Flow
Plaintext
[ Browse Catalog ] ---> [ Modify Basket ] ---> [ Checkout & Pay ]
GET /items          PATCH /user/cart      POST /user/orders
PATCH /user/cart/items/{id}: Modifies item quantities in the user's basket without taking money or altering inventory stock. Resets the 30-minute cart TTL.

POST /user/orders: Processes the active basket, runs payment validation, deducts stock, creates an order record, and clears the cart state.

Direct Order Flow
Plaintext
[ Direct Buy ] ---> POST /orders
Bypasses the shopping cart completely to purchase a specific item and quantity immediately.

Getting Started
Prerequisites
Go 1.18 or higher

Installation & Execution
Bash
go run main.go
The application will start listening at http://localhost:8080.

API Reference & Testing Commands
1. Catalog APIs
   Get All Items
   Method: GET

Path: /items

Query Params: category (optional), sort (optional, e.g., price)

cURL:

Bash
curl -X GET "http://localhost:8080/items?category=electronics&sort=price"
Get Item by ID
Method: GET

Path: /items/{id}

cURL:

Bash
curl -X GET "http://localhost:8080/items/1"
2. Cart APIs
   Add or Update Item in Cart
   Method: PATCH

Path: /user/cart/items/{id}

Headers: Content-Type: application/json

Body:

JSON
{
"user_id": 1,
"quantity": 2
}
cURL:

Bash
curl -X PATCH "http://localhost:8080/user/cart/items/1" \
-H "Content-Type: application/json" \
-d '{"user_id": 1, "quantity": 2}'
Remove Item from Cart
Method: DELETE

Path: /user/cart/items/{id}

Headers: Content-Type: application/json

Body:

JSON
{
"user_id": 1
}
cURL:

Bash
curl -X DELETE "http://localhost:8080/user/cart/items/1" \
-H "Content-Type: application/json" \
-d '{"user_id": 1}'
3. Checkout & Order APIs
   Checkout User Cart
   Method: POST

Path: /user/orders

Headers:

Content-Type: application/json

Idempotency-Key: <unique_string> (Required)

Body:

JSON
{
"user_id": 1
}
cURL (First Request):

Bash
curl -X POST "http://localhost:8080/user/orders" \
-H "Content-Type: application/json" \
-H "Idempotency-Key: key-test-1001" \
-d '{"user_id": 1}'
cURL (Testing 409 Conflict - Same Key, Different Payload):

Bash
curl -X POST "http://localhost:8080/user/orders" \
-H "Content-Type: application/json" \
-H "Idempotency-Key: key-test-1001" \
-d '{"user_id": 2}'
Direct Order (Bypass Cart)
Method: POST

Path: /orders

Headers: Content-Type: application/json

Body:

JSON
{
"user_id": 1,
"items": [
{
"item_id": 2,
"quantity": 3
}
]
}
cURL:

Bash
curl -X POST "http://localhost:8080/orders" \
-H "Content-Type: application/json" \
-d '{
"user_id": 1,
"items": [{"item_id": 2, "quantity": 3}]
}'
4. User Order History API
   Get User Orders
   Method: GET

Path: /users/{id}

cURL:

Bash
curl -X GET "http://localhost:8080/users/1"