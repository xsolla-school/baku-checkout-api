# checkout-api — Xsolla School training project

Simple Go HTTP checkout API. Built incrementally across lectures.

## Commands

```bash
go run main.go              # starts on :8080
go test -v ./handlers/      # handler tests (see quirks below)
go vet ./...                # passes; no linter config exists
```

## Project structure

| Path | Role |
|---|---|
| `main.go` | Entrypoint, wires store → handler, registers routes |
| `handlers/` | HTTP handlers, test suite, inline mock payment |
| `models/` | Item, LineItem, Order, Cart structs |
| `store/` | In-memory storage with seed data (Laptop/Mouse/Keyboard) |
| `payment/` | Defines `PaymentService` interface + `MockPaymentService` — **not wired** into handlers |
| `Xsoola-checkout/` | [Bruno](https://www.usebruno.com/) API collection |

## Quirks & gotchas

- **Tests are broken.** `TestCreateOrder` sends `"line_items"` in JSON body but `CreateOrderRequest` expects `"items"` — the items array is empty → total=0 → payment declines → status 402 instead of 201.
- **`payment/` package is orphaned.** `handlers.go` uses its own `mockProcessPayment()` instead. Any work integrating the two must also update tests.
- **`handlers.go:212` — `UpdateItemQuantityInCart` is a stub** (empty body after method check).
- **No CI, no linter, no Makefile.** Only `go vet ./...` is available.
- **No `.env` loading** in code, despite `.env` being gitignored.
- **Endpoints**: `GET /items`, `GET /items/{id}`, `POST /orders`, `GET /user/cart`, `POST /user/cart` (cart uses `X-User-ID` header).

## Branch convention

Upstream remote `school`:
- `week-XX/lecture-XX(-starter)` — scaffold with TODOs + pre-written tests
- `week-XX/lecture-XX/final` — completed solution
