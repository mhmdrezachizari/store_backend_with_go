# 🛒 Shop API

A modern E-Commerce REST API built with Go, Fiber, PostgreSQL, and JWT Authentication.

## 🚀 Features

- User Registration
- User Login
- JWT Authentication
- Protected Routes
- Product Management
- Category Management
- Shopping Cart
- Order Management
- PostgreSQL Database
- GORM ORM
- Environment Variables Support
- Middleware Support
- RESTful API Design
- Docker Ready
- Clean Architecture

---

## 🏗️ Tech Stack

- Go
- Fiber
- PostgreSQL
- GORM
- JWT
- Docker
- Swagger
- Redis (Future)
- Elasticsearch (Future)

---

## 📁 Project Structure

```text
shop-api/
│
├── cmd/
│   └── main.go
│
├── internal/
│   ├── handlers/
│   ├── services/
│   ├── repositories/
│   ├── middleware/
│   ├── validators/
│   ├── dto/
│   ├── models/
│   └── config/
│
├── database/
│   └── postgres.go
│
├── routes/
│   └── routes.go
│
├── docs/
│
├── .env
├── .gitignore
├── docker-compose.yml
├── Dockerfile
└── go.mod
```

---

## 🔐 Authentication

Authentication is implemented using JWT (JSON Web Token).

### Register

```http
POST /api/auth/register
```

Request:

```json
{
  "name": "Mohammadreza",
  "email": "test@gmail.com",
  "password": "12345678"
}
```

Response:

```json
{
  "message": "user created successfully"
}
```

---

### Login

```http
POST /api/auth/login
```

Request:

```json
{
  "email": "test@gmail.com",
  "password": "12345678"
}
```

Response:

```json
{
  "token": "jwt-token"
}
```

---

### Protected Route

```http
GET /api/profile
```

Header:

```text
Authorization: Bearer JWT_TOKEN
```

---

## 📦 Products

### Create Product

```http
POST /api/products
```

Request:

```json
{
  "title": "iPhone 17",
  "description": "Apple Device",
  "price": 1500,
  "stock": 10
}
```

---

### Get Products

```http
GET /api/products
```

---

### Get Product

```http
GET /api/products/:id
```

---

### Update Product

```http
PUT /api/products/:id
```

---

### Delete Product

```http
DELETE /api/products/:id
```

---

## 🛒 Cart

### Add Product To Cart

```http
POST /api/cart
```

Request:

```json
{
  "product_id": 1,
  "quantity": 2
}
```

---

### View Cart

```http
GET /api/cart
```

---

### Remove From Cart

```http
DELETE /api/cart/:id
```

---

## 📋 Orders

### Create Order

```http
POST /api/orders
```

---

### Get User Orders

```http
GET /api/orders
```

---

## ⚙️ Environment Variables

Create a `.env` file:

```env
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=shop

JWT_SECRET=super-secret-key
JWT_EXPIRE=24
```

---

## 🐳 Docker

Build:

```bash
docker build -t shop-api .
```

Run:

```bash
docker run -p 8080:8080 shop-api
```

---

## 🐘 PostgreSQL

Create database:

```sql
CREATE DATABASE shop;
```

---

## 🧪 Running Project

Install dependencies:

```bash
go mod tidy
```

Run application:

```bash
go run cmd/main.go
```

---

## 🔒 Security

- Password Hashing using bcrypt
- JWT Authentication
- Middleware Protection
- Request Validation
- Environment Variables

---

## 📈 Future Improvements

- Refresh Token
- Redis Cache
- Email Verification
- Password Reset
- Elasticsearch
- RabbitMQ
- Kubernetes Deployment
- CI/CD Pipeline
- Prometheus Monitoring
- OpenTelemetry

---

## 👨‍💻 Author

Mohammadreza Chizari

Backend Developer | Go | Python | Django | PostgreSQL
