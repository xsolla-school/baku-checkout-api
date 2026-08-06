# checkout-api - fixes + homework

## Running it

```
go mod tidy   # (see NOTE at top of go.mod if you're on a restricted network)
go build ./...
go vet ./...
go test ./... -race
DATABASE_URL="host=localhost port=5432 user=postgres password=postgres dbname=checkout sslmode=disable" go run ./cmd/server
```

## Bugs fixed (see inline `BUG FIX` comments in each file for the "why")

- **Cart/order routes had no auth wired up in `main.go`** - handlers were registered directly instead of through `h.RequireAuth`, so every request to them 401'd regardless of who called it.
- **`InMemStore` had real data races** on every map field (reproduced with `go test -race`, fixed with a `sync.Mutex`).
- **`InMemStore.CreateOrder` never checked/decremented stock**, unlike the Postgres store - unlimited overselling. Fixed, with a regression test.
- **Double-charge risk**: if `CreateOrder` failed *after* a successful mock payment, nothing was cached under the idempotency key, so a client retry would re-charge the card. Now refunds and caches the failure.
- **`PostgresStore` used a single `*pgx.Conn`** (not safe for concurrent use) - switched to `*pgxpool.Pool`.
- **`GET /token`** carried a JSON body; changed to `POST /token`.
- **204 responses had a `"null"` body** (`writeJSON(w, 204, nil)`) - a protocol violation. Fixed to a bare `WriteHeader(204)`.
- **Hardcoded DB password in source** - now reads `DATABASE_URL`.
- **Password max length was an arbitrary 25** - raised to bcrypt's real 72-byte limit (anything longer is silently truncated by bcrypt, so allowing it unbounded would be its own bug).
- `LinteItemResponse` typo -> `LineItemResponse`; refresh-token IDs generated via `len(map)+1` (collides after removal) -> real counter; dead commented-out code in `store.go` removed; added a defensive `WHERE stock >= $1` guard on the SQL stock decrement.
- Reconstructed the files needed to actually compile this package (`handlers/auth.go` with `RequireAuth`/JWT parsing/refresh-token hashing, `models.RefreshToken`, `handlers.RefreshTokenRequest`) - these were referenced throughout `handlers.go` and `handlers_test.go` but hadn't been uploaded.

---

## Homework

### 3. Compound index on `orders(user_id, status)`, proven with EXPLAIN ANALYZE

Migration: `migrations/000011_add_orders_user_status_index.up.sql`.

To prove it helped, run this against a Postgres instance with a decent amount of seeded data (a few thousand+ rows in `orders`, or the planner may just pick a seq scan regardless since the table's tiny):

```sql
-- 1. Baseline, before the index exists:
EXPLAIN ANALYZE
SELECT * FROM orders WHERE user_id = 42 AND status = 'pending';
-- Look for "Seq Scan on orders" and note the actual runtime.

-- 2. Apply the migration (creates idx_orders_user_id_status), then:
EXPLAIN ANALYZE
SELECT * FROM orders WHERE user_id = 42 AND status = 'pending';
-- Look for "Index Scan using idx_orders_user_id_status on orders" and a
-- lower actual runtime + far fewer rows scanned than the seq scan.
```

What "helped" looks like in the output: the seq scan plan's `actual time=...` and `rows=` reflect scanning the *whole table*; the index scan plan's `rows=` should match (roughly) just the matching orders, and total `actual time` should drop, often dramatically as the table grows. The two single-column indexes that already existed (`idx_orders_user_id`, `idx_orders_status`) each only help filter on *one* of the two predicates - Postgres can use `BitmapAnd` to intersect them, but a single compound index serving both predicates directly is generally faster and is what real "find this user's orders in status X" queries want.

### 4. Race condition: two goroutines, one item, `SELECT FOR UPDATE` prevents overselling

Already implemented as an automated test rather than a one-off script - see `store/inmem_store_test.go`:

```go
func TestCreateOrder_ConcurrentOrdersCannotOversell(t *testing.T) {
    s := NewInMemStore()
    s.items[1].Stock = 1 // exactly one Laptop left

    var wg sync.WaitGroup
    results := make(chan error, 2)
    for i := 0; i < 2; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            _, err := s.CreateOrder(context.Background(), 1,
                []models.LineItem{{ItemID: 1, Quantity: 1, Price: 120000}},
                120000, "paid")
            results <- err
        }()
    }
    wg.Wait()
    close(results)
    // exactly one succeeds, one fails with "insufficient stock", stock ends at 0
}
```

Run it with `go test ./store/... -race -run ConcurrentOrders -v`.

For the *Postgres* version specifically, `PostgresStore.CreateOrder` (`store/postgres_store.go`) does the equivalent with a real row lock:

```go
err := q.GetItemByIDForUpdate(ctx, lineItem.ItemID).Scan(...)  // SELECT ... FOR UPDATE
if item.Stock < lineItem.Quantity {
    return nil, fmt.Errorf("insufficient stock ...")
}
```

`SELECT ... FOR UPDATE` takes a row-level lock on that item's row for the duration of the transaction. If two transactions both try to lock item 1's row at once, the second one *blocks* until the first commits or rolls back - it doesn't get a stale read of `stock`. By the time it acquires the lock, it sees the first transaction's already-decremented value, so the stock check correctly rejects it instead of both transactions reading `stock=1`, both deciding "there's enough", and both decrementing to `0` and `-1`. Without `FOR UPDATE` (plain `SELECT`), that lost-update race is exactly what would happen.

To see it against real Postgres: seed one item with `stock=1`, fire two concurrent `CreateOrder` calls for it (e.g. two goroutines each hitting the running server with `POST /orders`), and confirm one gets `201` and the other gets an error, with `stock` ending at `0`, never `-1`.

### 7. Function, procedure, trigger

See `migrations/000012_item_stock_function_procedure_trigger.up.sql`:
- **`is_item_in_stock(item_id, quantity)`** - a `FUNCTION`, since it returns a value and is meant to be used in `SELECT`/`WHERE` (e.g. `SELECT * FROM items WHERE is_item_in_stock(id)`).
- **`increase_item_stock(item_id, amount)`** - a `PROCEDURE`, since restocking is an action/side effect (no return value), invoked with `CALL increase_item_stock(1, 20)`.
- **`trg_items_set_updated_at`** - a `BEFORE UPDATE` trigger on `items` that stamps `updated_at := NOW()` automatically, so nothing that writes to `items` has to remember to do it (or can forget/get it wrong).

### 8. Non-relational DB example (Redis)

Redis is a good fit here for exactly what this project already half-builds by hand: the idempotency-key cache (`Handler.idempotencyCache`) and, potentially, cart data - both are key-value shaped, both benefit from Redis's native `TTL`/`EXPIRE` instead of the hand-rolled sweep goroutine currently in `handlers.go`. Using `github.com/redis/go-redis/v9`:

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

	// Create / Insert
	err := rdb.Set(ctx, "idempotency:key-001", `{"status":201,"body":"..."}`, 24*time.Hour).Err()
	if err != nil {
		panic(err)
	}

	// Retrieve
	val, err := rdb.Get(ctx, "idempotency:key-001").Result()
	if err == redis.Nil {
		fmt.Println("not found")
	} else if err != nil {
		panic(err)
	} else {
		fmt.Println("cached response:", val)
	}

	// Update (Set again just overwrites)
	rdb.Set(ctx, "idempotency:key-001", `{"status":201,"body":"...updated..."}`, 24*time.Hour)

	// Delete
	rdb.Del(ctx, "idempotency:key-001")
}
```

The win over the current in-memory map: it survives a server restart, works across multiple server instances (the in-memory map is per-process, so two replicas behind a load balancer would each have their own idempotency cache and could both charge a card on retry), and `SET ... EX` gives you expiry for free instead of the manual `sweepIdempotencyCache` goroutine.

### 5 & 6 (conceptual, no code deliverable)

- **DB wiring**: `main.go` builds one `*pgxpool.Pool` at startup and hands it to `store.NewPostgresStore`, which wraps it in a small `Query` type (`store/query.go`) that just needs anything satisfying `Query`/`QueryRow`/`Exec` - both a bare pool and an in-flight `pgx.Tx` satisfy that, which is how `PostgresStore.CreateOrder` runs several queries against `q := s.WithTx(tx)` inside one transaction while every other method runs straight against the pool via `s.DB()`.
- **Normalization (slide 12)**: without the slide content I can't grade a specific answer, but the schema here is already reasonably normalized to 3NF - `items`, `orders`, `line_items` (join table storing `price` at time of purchase, which is intentional denormalization for a historical/audit reason, not a normalization bug), `carts`, `users`, `refresh_tokens` each own a single entity with no repeating groups or transitive dependencies. If you paste the slide's actual un-normalized table, I can walk the 1NF/2NF/3NF steps against it directly.
