# Checkout API

Xsolla School training project — a simplified checkout API in Go, built up across lectures from a bare HTTP server to a service with Postgres persistence, JWT auth and idempotent ordering.

## Setup

Requires Go 1.26, PostgreSQL and [golang-migrate](https://github.com/golang-migrate/migrate).

```bash
cp .env.example .env          # then fill in DATABASE_URL and JWT_SECRET
migrate -path migrations -database "$DATABASE_URL" up
go run .
```

`JWT_SECRET` must be at least 32 characters — the server refuses to start otherwise. `JWT_TTL` (default `15m`) and `REFRESH_TTL` (default `168h`) are optional.

## Auth

`POST /users` and `POST /sessions` both return a token pair:

```json
{ "token": "eyJ...", "refresh_token": "dc97...", "user": { "id": 11, "email": "a@b.com" } }
```

- **Access token** — a 15-minute JWT whose subject is the user id. Send it as `Authorization: Bearer <token>` on every protected endpoint.
- **Refresh token** — 32 random bytes, stored only as a SHA-256 hash, so a database leak yields nothing usable.

Rotation is available two ways, both running the same code: `GET /token` (refresh token as the bearer credential) and `POST /sessions/refresh` (in the body). Each rotation issues a new pair and revokes the old refresh token in the same transaction.

Presenting an already-rotated token means two parties hold it, so **every** refresh token for that user is revoked. The user can log in again with a password; the account is not locked.

## Endpoints

| Method | Path | Auth | Purpose |
|--------|------|------|---------|
| POST | `/users` | — | Sign up; returns a token pair |
| POST | `/sessions` | — | Log in; returns a token pair |
| POST | `/sessions/refresh` | — | Rotate the pair (token in body) |
| GET | `/token` | refresh | Rotate the pair (token as bearer) |
| GET | `/items` | — | List catalog items |
| GET | `/items/{id}` | — | One catalog item |
| GET | `/users/{email}` | access | Look up a user |
| GET | `/users/{id}/orders` | access | Order history (own id only) |
| POST | `/orders` | access | Order from items in the body |
| GET | `/user/cart` | access | The caller's cart |
| POST | `/user/cart` | access | Create a cart |
| PATCH | `/user/cart/items/{id}` | access | Update a line item's quantity |
| DELETE | `/user/cart/items/{id}` | access | Remove a line item |
| POST | `/user/orders` | access | Order from the cart (idempotent) |

Every endpoint takes the user from the token. No request body carries a `user_id`, and the JSON decoder rejects unknown fields, so a stale one is a `400` rather than a silent impersonation attempt.

## Behaviour worth knowing

**Prices** are read from the catalog when an item is added, never from the client.

**Carts** expire after 30 minutes of inactivity; every cart operation resets the timer. Removing the last line deletes the cart, and a user with no cart reads back an empty one (`200`, not `404`).

**Idempotency** — `POST /user/orders` requires an `Idempotency-Key` header. Records are kept 24 hours and scoped to `(user_id, key)`, so one user's key can never return another's order. A failed payment is cached too: retrying that key replays the `402`, and a fresh key is needed to try again.

**Payment** is simulated and fails roughly 1 call in 3, with 4 attempts and exponential backoff — so a `402` is reachable in practice, about 1.2% of the time.

## Testing

The Postman collection (`checkout-api.postman_collection.json`, gitignored) covers all of the above — 52 requests, 116 assertions, runnable top to bottom against a fresh database:

```bash
newman run checkout-api.postman_collection.json
```

```bash
go vet ./...
gofmt -l .
```

## Project structure

```
checkout-api/
├── main.go             # wiring: config, pool, store, handlers
├── config/             # .env loading and validation
├── auth/               # JWT issuing/parsing, refresh token generation
├── handlers/           # HTTP handlers, middleware, request/response types
├── store/              # Postgres queries
├── models/             # domain models
├── migrations/         # golang-migrate SQL
└── practice_redis/     # standalone Redis exercise, not used by the API
```

Each lecture has a `week-XX/lecture-XX` starter branch and a `week-XX/lecture-XX-final` reference branch.

## License

Internal — Xsolla School use only.
