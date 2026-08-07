# Week 2 - Lecture 2
## Application Security

### Overview

This lecture focuses on securing the application using JWT authentication, refresh tokens, middleware, bcrypt, and environment variables.

---

## Technologies

- Go
- PostgreSQL
- JWT
- bcrypt
- crypto/rand
- godotenv

---

## Features

- User registration
- User login
- Password hashing
- JWT authentication
- Refresh Tokens
- Refresh Token Rotation
- JWT Middleware
- Protected Routes
- Environment Variables
- Secure Random Token Generation

---

## Project Structure

```
handlers/
    Authentication endpoints

middleware/
    JWT middleware

store/
    Database operations

models/
    Application models
```

---

## Environment Variables

Create a `.env` file.

Example:

```env
DATABASE_URL=postgres://postgres:postgres@localhost:5432/week02_lecture02?sslmode=disable

JWT_SECRET=your_secret_here
```

---

## Database Setup

Create the database.

```sql
CREATE DATABASE week02_lecture02;
```

Run migrations.

```bash
migrate -path migrations \
-database "postgres://postgres:postgres@localhost:5432/week02_lecture02?sslmode=disable" \
up
```

---

## Run

```bash
go mod tidy

go run .
```

Server:

```
localhost:8080
```

---

## Authentication Flow

### Register

```
POST /signup
```

Creates a new user.

---

### Login

```
POST /login
```

Returns:

- JWT Access Token
- Refresh Token

Passwords are stored using bcrypt.

---

### Refresh JWT

```
GET /token
```

Uses a valid refresh token to:

- generate a new JWT
- generate a new refresh token
- deactivate the previous refresh token

(Token Rotation)

---

## Protected Endpoints

These endpoints require a valid JWT.

```
GET /user/cart

DELETE /user/cart/items/{id}

POST /orders
```

Authorization header:

```
Authorization: Bearer <jwt>
```

---

## Middleware

The JWT middleware:

- reads the Authorization header
- validates the JWT
- extracts the authenticated user ID
- stores it inside `context.Context`
- passes the request to the handler

Handlers retrieve it using:

```go
userID := GetUserID(r.Context())
```

---

## Request Flow

```
HTTP Request
      │
      ▼
JWT Middleware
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

## Security Concepts

- bcrypt password hashing
- JWT authentication
- Refresh Tokens
- Token Rotation
- Cryptographically Secure Random Number Generation (`crypto/rand`)
- Middleware
- Request Context

---

## Notes

Refresh tokens are stored in PostgreSQL.

JWTs are **not** stored in the database.

JWTs are verified using the server's signing secret.