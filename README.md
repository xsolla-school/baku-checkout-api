# Week 2 - Lecture 1
## PostgreSQL Integration, Transactions & Race Conditions

### Overview

This lecture focuses on integrating PostgreSQL into a Go application, implementing transactions, preventing race conditions, and understanding database fundamentals.

---

## Technologies

- Go
- PostgreSQL
- pgxpool
- golang-migrate

---

## Features

- PostgreSQL integration
- Connection pooling with `pgxpool`
- Transactional order creation
- Row-level locking using `SELECT ... FOR UPDATE`
- Database normalization
- SQL Functions
- SQL Procedures
- SQL Triggers
- SQL Migrations
- Context propagation (`context.Context`)

---

## Project Structure

```
handlers/
    HTTP handlers

store/
    Database layer (PostgreSQL)

models/
    Domain models

migrations/
    Database schema + SQL objects
```

---

## Database Setup

Create a PostgreSQL database.

Example:

```sql
CREATE DATABASE week02_lecture01;
```

Run migrations:

```bash
migrate -path migrations \
-database "postgres://postgres:postgres@localhost:5432/week02_lecture01?sslmode=disable" \
up
```

---

## Run the Application

```bash
go mod tidy

go run .
```

Server starts on

```
localhost:8080
```

---

## Demonstrating Race Condition Protection

1. Set an item's stock to `1`.

2. Send two concurrent:

```
POST /orders
```

requests.

Result:

- First request succeeds.
- Second request waits for the lock.
- Second request returns "not enough stock".
- Stock never becomes negative.

Implemented using:

```sql
SELECT ... FOR UPDATE
```

inside a database transaction.

---

## SQL Objects Implemented

### Function

Checks whether enough stock exists.

```sql
SELECT is_item_in_stock(1, 2);
```

---

### Procedure

Increase stock.

```sql
CALL increase_item_stock(1, 5);
```

---

### Trigger

Automatically updates

```
updated_at
```

whenever an item is modified.

---

## Request Flow

```
HTTP Request
      │
      ▼
Handler
      │
      ▼
Store
      │
      ▼
PostgreSQL
      │
      ▼
JSON Response
```

---

## Key Concepts

- Transactions
- Commit / Rollback
- Row locking
- Connection Pooling
- Context propagation
- SQL Functions
- SQL Procedures
- SQL Triggers
- Database Normalization