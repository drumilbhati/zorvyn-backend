# Zorvyn Backend - Finance Dashboard API

A secure, minimal finance dashboard backend API built with Go. Tracks user transactions, categories, and provides analytics dashboards with role-based access control (RBAC).

## Table of Contents

- [Architecture](#architecture)
- [Design Decisions](#design-decisions)
- [Database Schema](#database-schema)
- [API Endpoints](#api-endpoints)
- [Authentication & Authorization](#authentication--authorization)
- [Features](#features)
- [Extra Features Implemented](#extra-features-implemented)
- [Setup & Deployment](#setup--deployment)
- [Environment Variables](#environment-variables)

---

## Architecture

### Layered Architecture Pattern

The application follows a clean, layered architecture for separation of concerns:

```
┌─────────────────────────────────────────┐
│         HTTP Handlers & Routers         │
│  (handler/ package - API contracts)     │
└────────────┬────────────────────────────┘
             ↓
┌─────────────────────────────────────────┐
│  Middleware Layer                       │
│  (auth, rate limiting)                  │
└────────────┬────────────────────────────┘
             ↓
┌─────────────────────────────────────────┐
│  Business Logic Stores                  │
│  (store/ package - domain operations)   │
└────────────┬────────────────────────────┘
             ↓
┌─────────────────────────────────────────┐
│  Data Access Layer                      │
│  (database/ & PostgreSQL driver)        │
└────────────┬────────────────────────────┘
             ↓
┌─────────────────────────────────────────┐
│  PostgreSQL Database with Enums         │
└─────────────────────────────────────────┘
```

### Package Structure

- **`main.go`** — Entry point, router initialization, middleware/store setup
- **`handler/`** — HTTP request handlers, input validation, response formatting
- **`store/`** — Business logic, database queries, RBAC enforcement
- **`middleware/`** — Authentication, rate limiting, request logging, request interceptors
- **`database/`** — PostgreSQL connection management
- **`model/`** — Data structures (users, transactions, categories)
- **`util/`** — Helper functions (password hashing, permissions)
- **`migration/`** — Database schema and initial setup

---

## Design Decisions

### 1. **Minimal & Prototype Code**
- Focused on clarity and correctness over enterprise patterns
- Avoided complex frameworks; used standard library + gorilla/mux
- No ORM; direct SQL queries for control and performance
- Single-responsibility functions

### 2. **Security-First Approach**

#### Data Isolation
- **Users see only their own transactions** — Enforced at store layer with user context
- **Admins can manage users** — Role-based checks on every operation
- **No ambient authority** — User ID from JWT claims, never from client input

#### Authentication
- **JWT (HS256)** with claims: `userID`, `role`
- Token issued on login, validated on protected routes
- Claims used throughout request context

#### Password Security
- **bcrypt** hashing (golang.org/x/crypto) prevents credential theft
- Passwords never logged or returned in responses

#### Rate Limiting
- **Token bucket algorithm** (golang.org/x/time/rate)
- **Per-IP** tracking to prevent distributed attacks
- **Strict login limit** (2 req/s) and **global limit** (10 req/s)
- Responds with HTTP 429 + RFC-compliant headers

### 3. **Database Design**

#### Type Safety with PostgreSQL Enums
- **`transaction_type`** — Income | Expense (prevents invalid state)
- **`user_role`** — Viewer | Analyst | Admin (enforces RBAC at DB level)

#### Indexing Strategy
- Transactions indexed by `userId` (query user's history)
- Transactions indexed by `categoryId` (filter by category)
- Transactions indexed by `transactionDate` (range queries, trend analysis)

#### UUID Primary Keys
- **Distributed**: Can be generated client-side or in-database
- **Non-sequential**: Prevents ID enumeration attacks
- **PostgreSQL `gen_random_uuid()`** for DB-side generation

### 4. **API Design**

#### RESTful with Resource Nesting
- `/api/users` — User CRUD
- `/api/transactions` — Transaction CRUD
- `/api/users/{userId}/transactions` — User's transactions (data isolation)
- `/api/users/{userId}/dashboard` — User analytics (read-only)

#### Pagination
- **Query params**: `?limit=20&offset=0` (default limit: 10, max: 100)
- **Response structure**: includes `total`, `limit`, `offset`, `totalPages`
- Applied to all list endpoints for scalability

#### Error Handling
- **Typed errors** in store layer (ErrUnauthorized, ErrNotFound, etc.)
- Consistent HTTP status codes (401, 403, 404, 422, 500)
- JSON error responses with descriptive messages

### 5. **Stateless Design**
- No server-side sessions; JWT is self-contained
- Each request includes full auth context
- Horizontally scalable (can run multiple instances)

---

## Database Schema

### Tables

#### `users`
```sql
CREATE TABLE users (
    userId UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    passwordHash VARCHAR(255) NOT NULL,
    role user_role NOT NULL,  -- 'Viewer', 'Analyst', 'Admin'
    status VARCHAR(50) NOT NULL,
    createdAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updatedAt TIMESTAMP
);
```

**Purpose**: User identity and authentication
**Constraints**: Username & email are unique; role determines API permissions

---

#### `categories`
```sql
CREATE TABLE categories (
    categoryId UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    createdAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updatedAt TIMESTAMP
);
```

**Purpose**: Transaction classification (e.g., "Groceries", "Rent", "Salary")
**Note**: Admin-only creation/deletion; shared across all users

---

#### `transactions`
```sql
CREATE TABLE transactions (
    transactionId UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    userId UUID NOT NULL REFERENCES users(userId),
    amount DECIMAL(10, 2) NOT NULL,
    currency VARCHAR(10) NOT NULL,
    transactionType transaction_type NOT NULL,  -- 'Income', 'Expense'
    categoryId UUID REFERENCES categories(categoryId),
    transactionDate TIMESTAMP NOT NULL,
    description TEXT,
    createdAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updatedAt TIMESTAMP
);
```

**Purpose**: User financial records
**Indexes**:
- `idx_transactions_userId` — Fast user history queries
- `idx_transactions_categoryId` — Filter by category
- `idx_transactions_date` — Range queries for trends

---

### Custom Types (PostgreSQL Enums)

#### `transaction_type`
```sql
CREATE TYPE transaction_type AS ENUM ('Income', 'Expense');
```
Ensures only valid financial transaction types.

#### `user_role`
```sql
CREATE TYPE user_role AS ENUM ('Viewer', 'Analyst', 'Admin');
```

**Role Permissions**:

| Role | Users | Transactions (View) | Transactions (Modify) | Categories | Dashboard |
|------|-------|-----------|-----------|-----------|-----------|
| **Viewer** | Read own |  No access |  No | Read all |  Read own analytics |
| **Analyst** | Read own |  Read all (read-only) |  Cannot change any | Read all |  Read own analytics |
| **Admin** | CRUD all |  CRUD all |  CRUD all | CRUD all |  Read all analytics |

---

## API Endpoints

### Authentication

#### `POST /api/auth/login`
**Rate Limit**: 2 req/s per IP (strict)
```json
Request:
{
  "username": "alice",
  "password": "securepass123"
}

Response:
{
  "token": "eyJhbGc...",
  "expiresIn": 86400
}
```

---

### Users

#### `GET /api/users?limit=10&offset=0`
**Auth**: Required | **Roles**: Admin
Lists all users with pagination.

#### `POST /api/users`
**Auth**: Required | **Roles**: Admin
```json
{
  "username": "bob",
  "email": "bob@example.com",
  "password": "pass123",
  "role": "Analyst"
}
```

#### `GET /api/users/{id}`
**Auth**: Required | **Roles**: Admin, Owner (self)

#### `PUT /api/users/{id}`
**Auth**: Required | **Roles**: Admin
Updates user details (not password via this endpoint).

#### `DELETE /api/users/{id}`
**Auth**: Required | **Roles**: Admin
Soft or hard delete based on implementation.

---

### Transactions

#### `POST /api/transactions`
**Auth**: Required | **Roles**: Analyst, Admin
```json
{
  "amount": 50.00,
  "currency": "USD",
  "transactionType": "Expense",
  "categoryId": "abc123...",
  "transactionDate": "2026-04-01T10:30:00Z",
  "description": "Groceries at Whole Foods"
}
```

#### `GET /api/transactions/{id}`
**Auth**: Required | **Roles**: Analyst, Admin
Users see own; admins see any.

#### `PUT /api/transactions/{id}`
**Auth**: Required | **Roles**: Analyst (own), Admin (any)

#### `DELETE /api/transactions/{id}`
**Auth**: Required | **Roles**: Analyst (own), Admin (any)

---

### User Transactions (Scoped)

#### `GET /api/users/{userId}/transactions?limit=10&offset=0`
**Auth**: Required
Lists user's transactions. Users see own; admins see any user's.

#### `GET /api/users/{userId}/transactions/type/{type}`
**Query**: `?limit=10&offset=0`
Filter user's transactions by type (Income/Expense).

#### `GET /api/users/{userId}/transactions/category/{categoryId}`
**Query**: `?limit=10&offset=0`
Filter user's transactions by category.

#### `GET /api/users/{userId}/transactions/range`
**Query**: `?startDate=2026-01-01&endDate=2026-04-01&limit=10&offset=0`
Date range filtering.

---

### Categories

#### `GET /api/categories?limit=10&offset=0`
**Auth**: Required | **Roles**: All
All users can view categories.

#### `POST /api/categories`
**Auth**: Required | **Roles**: Admin
```json
{
  "name": "Groceries"
}
```

#### `GET /api/categories/{id}`
**Auth**: Required

#### `DELETE /api/categories/{id}`
**Auth**: Required | **Roles**: Admin

---

### Dashboard (Analytics)

#### `GET /api/users/{userId}/dashboard/overview`
**Auth**: Required
Total income/expense, net balance.
```json
{
  "totalIncome": 5000.00,
  "totalExpense": 2500.00,
  "balance": 2500.00,
  "currency": "USD"
}
```

#### `GET /api/users/{userId}/dashboard/category-summary?limit=10&offset=0`
Breakdown by category with totals.

#### `GET /api/users/{userId}/dashboard/recent-activity?limit=10&offset=0`
Latest transactions chronologically.

#### `GET /api/users/{userId}/dashboard/monthly-trend`
Income/Expense by month (last 12 months).

#### `GET /api/users/{userId}/dashboard/weekly-trend`
Income/Expense by week (last 12 weeks).

---

## Authentication & Authorization

### JWT Token Structure

```
Header:
{
  "alg": "HS256",
  "typ": "JWT"
}

Payload:
{
  "userID": "550e8400-e29b-41d4-a716-446655440000",
  "role": "Analyst",
  "iat": 1712192400,
  "exp": 1712278800  // 24 hours
}

Signature:
HMACSHA256(
  base64UrlEncode(header) + "." + base64UrlEncode(payload),
  secret
)
```

**Token Secret**: Environment variable `JWT_SECRET` (32+ bytes recommended)

### Middleware Stack

Every request applies:

1. **Request Logging** — Logs method, URI, user context, IP address
2. **CORS** — Allows cross-origin requests from any domain
3. **Rate Limiting** — Per-IP token bucket (10 req/s global, 2 req/s on login)
4. **Auth Middleware** — Validates JWT, extracts claims, sets context (on protected routes)
5. **Handler** — Receives authenticated request with `userID` and `role`
6. **Response Logging** — Logs status code and request latency

### Permission Checks

Implemented at **store layer** (not handler):

```go
// Example: User can update only own transaction
if callerRole != "Admin" && callerUserID != transaction.UserID {
    return nil, ErrUnauthorized
}
```

---

## Features

### Core Features

- **User Management** — Create, read, update, delete users (admin-only)
- **Transaction Viewing** — Analysts view all transactions (read-only); Viewers cannot access transactions
- **Category Management** — Create and manage expense categories (admin-only)
- **Data Isolation** — Viewers see zero transactions; Analysts see all transactions but read-only
- **Role-Based Access Control** — Viewer (analytics-only), Analyst (view all transactions, read-only), Admin (modify all)
- **Dashboard Analytics** — All authenticated users can view their own analytics
- **Authentication** — JWT-based login with 24h expiry
- **Password Security** — bcrypt hashing

### Extra Features Implemented

#### 1. **Rate Limiting**
- Token bucket algorithm (golang.org/x/time/rate)
- Per-IP tracking preventing brute force and DDoS
- Strict limit on `/api/auth/login` (2 req/s) to prevent credential stuffing
- Global limit (10 req/s) on all protected endpoints
- HTTP 429 responses with `Retry-After` headers

#### 2. **Pagination**
- All list endpoints support `?limit=X&offset=Y` query params
- Response includes `total`, `limit`, `offset`, `totalPages`
- Default limit: 10, max limit: 100 (prevents large response abuse)
- Applied to:
  - User list
  - Transaction list (all variants)
  - Category list
  - Dashboard analytics (category summary, recent activity)

#### 3. **Advanced Filtering**
- **By Type**: Filter transactions by Income/Expense
- **By Category**: Filter by categoryId
- **By Date Range**: startDate/endDate query parameters
- All filters respect user's data isolation (users see own; admins see all)

#### 4. **Comprehensive Error Handling**
- Typed errors in store layer:
  - `ErrNotFound` — Resource doesn't exist
  - `ErrUnauthorized` — No permission
  - `ErrConflict` — Duplicate (e.g., username)
  - `ErrInvalidInput` — Validation failure
- Consistent HTTP status codes:
  - 400 Bad Request (validation)
  - 401 Unauthorized (auth failure)
  - 403 Forbidden (permission denied)
  - 404 Not Found
  - 409 Conflict
  - 422 Unprocessable Entity
  - 429 Too Many Requests (rate limit)
  - 500 Internal Server Error

#### 5. **Request Validation**
- Email format validation
- Password strength checks
- Amount and currency validation
- Type enum validation
- Date format validation
- Pagination bounds validation

#### 6. **Financial Calculations**
- Dashboard overview: total income, total expense, net balance
- Monthly/weekly trend aggregation
- Category-wise spending summary
- All calculations enforce user isolation

#### 7. **Database Optimizations**
- PostgreSQL enums for type safety
- Strategic indexes on frequently queried columns
- UUID generation eliminates ID enumeration attacks
- Prepared statement pattern prevents SQL injection

#### 8. **Stateless & Scalable Design**
- No server-side sessions
- JWT tokens are self-contained
- Horizontally scalable deployment
- Each instance operates independently

#### 9. **Health Checks**
- `GET /api/health` endpoint (no auth required)
- Reports API status and database connectivity
- Returns 200 OK or 503 Service Unavailable
- Useful for load balancers and monitoring

#### 10. **Comprehensive Request Logging**
- **Request Logging**: All API requests logged with method, URI, user context, IP address
- **Response Logging**: Response status codes and latency (milliseconds)
- **Authentication Events**: Login attempts, password verification, token generation
- **Error Tracking**: Detailed error logs with context for debugging
- **Handler-Level Logging**: Operation-specific logs (e.g., category creation, user updates)
- **Log Format**: Structured logs with timestamps and categorized prefixes:
  - `[REQUEST]` — Incoming API requests
  - `[RESPONSE]` — Outgoing responses with status and latency
  - `[AUTH]` — Authentication events
  - `[USER]` — User management operations
  - `[CATEGORY]` — Category operations
  - `[TRANSACTION]` — Transaction operations
  - `[DASHBOARD]` — Dashboard analytics operations

Example logs:
```
[REQUEST] POST /api/auth/login HTTP/1.1 | User: anonymous | IP: 203.0.113.0
[AUTH] Login attempt for username: admin
[AUTH] User found: admin (status: active)
[AUTH] Password verified for user: admin
[AUTH] Login successful for user: admin (role: Admin)
[RESPONSE] POST /api/auth/login | Status: 200 | Duration: 45ms

[REQUEST] POST /api/categories HTTP/1.1 | User: a1b2c3d4 (Admin) | IP: 203.0.113.0
[CATEGORY] CreateCategory: Admin a1b2c3d4 creating category: Transport
[CATEGORY] CreateCategory: Successfully created category Transport (ID: xyz789ab)
[RESPONSE] POST /api/categories | Status: 201 | Duration: 28ms
```

**Benefits**:
- **Debugging**: Identify where requests fail in the pipeline
- **Auditing**: Track all API usage and user actions
- **Performance Monitoring**: Latency tracking per endpoint
- **Security**: Monitor authentication attempts and access patterns
- **Operational Intelligence**: Understand API usage patterns

#### 11. **Clean Code & Minimal Dependencies**
- Only 6 dependencies (all production-grade):
  - `github.com/golang-jwt/jwt` — JWT signing/validation
  - `github.com/google/uuid` — UUID generation
  - `github.com/gorilla/mux` — HTTP routing
  - `github.com/lib/pq` — PostgreSQL driver
  - `golang.org/x/crypto` — bcrypt password hashing
  - `golang.org/x/time/rate` — Rate limiting
- Standard library for HTTP, JSON, database/sql

---

## Setup & Deployment

### Prerequisites

- Go 1.25.5+
- PostgreSQL 12+
- Docker & Docker Compose (optional, for Postgres)

### Local Development

#### 1. Clone the Repository
```bash
git clone <repo>
cd zorvyn-backend
```

#### 2. Set Environment Variables
```bash
cat > .env << EOF
DATABASE_URL=postgres://user:password@localhost:5432/zorvyn
JWT_SECRET=your-secret-key-min-32-chars-long!!
PORT=:3000
EOF
```

#### 3. Start PostgreSQL (Docker)
```bash
docker-compose up -d
```

#### 4. Run Database Migrations
```bash
# Using psql
psql -U postgres -h localhost -d zorvyn -f migration/schema.sql
```

#### 5. Build & Run
```bash
go mod tidy
go run main.go
```

Server starts on `http://localhost:3000`

#### 6. Test Health Endpoint
```bash
curl http://localhost:3000/api/health
```

#### 7. View API Documentation
```bash
# Swagger UI will be available at:
# http://localhost:3000/swagger/index.html
# Use it to test all API endpoints interactively
```

#### 8. View Application Logs
All API activity is logged to stdout with the following format:
```
[REQUEST] METHOD PATH PROTOCOL | User: <user-id> | IP: <ip-address>
[RESPONSE] METHOD PATH | Status: <status-code> | Duration: <ms>ms
```

**Example workflow**:
```bash
# Terminal 1: Start server (logs appear here)
go run main.go

# Terminal 2: Make a request
curl -X POST http://localhost:3000/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"Admin@123"}'

# Terminal 1 output:
# [REQUEST] POST /api/auth/login HTTP/1.1 | User: anonymous | IP: 127.0.0.1
# [AUTH] Login attempt for username: admin
# [AUTH] Password verified for user: admin
# [AUTH] Login successful for user: admin (role: Admin)
# [RESPONSE] POST /api/auth/login | Status: 200 | Duration: 42ms
```

---

### Docker Deployment

#### Build Docker Image
```bash
docker build -t zorvyn-backend:latest .
```

#### Run Container
```bash
docker run \
  -e DATABASE_URL="postgres://..." \
  -e JWT_SECRET="..." \
  -p 3000:3000 \
  zorvyn-backend:latest
```

#### Production Deployment
- Use PostgreSQL managed service (AWS RDS, Google Cloud SQL, etc.)
- Store `JWT_SECRET` in secrets manager (not .env)
- Enable HTTPS/TLS
- Set `PORT` environment variable for port binding
- Monitor health endpoint with load balancer
- **Log Management**: Redirect stdout/stderr to centralized logging system (e.g., CloudWatch, ELK Stack)
- **Monitoring**: Set up alerts for high error rates, slow response times, failed login attempts

---

## Environment Variables

| Variable | Required | Default | Example |
|----------|----------|---------|---------|
| `DATABASE_URL` | Yes | — | `postgres://user:pass@localhost:5432/zorvyn` |
| `JWT_SECRET` | Yes | — | `your-secret-key-min-32-chars-long!!` |
| `PORT` | No | `:3000` | `:8080` |

---

## Example Workflows

### 1. User Registration & Login

```bash
# Create admin user (via direct DB or admin endpoint)
INSERT INTO users (username, email, passwordHash, role, status)
VALUES ('admin', 'admin@example.com', '$2a$10$...', 'Admin', 'active');

# Login
curl -X POST http://localhost:3000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "pass123"}'

# Response
{"token": "eyJhbGc...", "expiresIn": 86400}
```

### 2. Create Transaction as Analyst

```bash
ADMIN_TOKEN="eyJhbGc..."

# Create expense
curl -X POST http://localhost:3000/api/transactions \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 25.50,
    "currency": "USD",
    "transactionType": "Expense",
    "categoryId": "...",
    "transactionDate": "2026-04-01T10:00:00Z",
    "description": "Coffee"
  }'
```

### 3. View Dashboard Analytics

```bash
curl http://localhost:3000/api/users/:userId/dashboard/overview \
  -H "Authorization: Bearer $USER_TOKEN"
```

---

## Performance Considerations

- **Pagination**: Prevents large result sets; default 10 items, max 100
- **Indexing**: 3 strategic indexes on transaction queries
- **Rate Limiting**: Prevents resource exhaustion
- **Connection Pooling**: Database/sql handles pooling automatically
- **Stateless**: No memory leaks from sessions

---

## Security Summary

| Aspect | Implementation |
|--------|---|
| **Authentication** | JWT HS256, 24h expiry |
| **Passwords** | bcrypt hashing |
| **Data Isolation** | Enforced at store layer |
| **Rate Limiting** | Token bucket per-IP |
| **SQL Injection** | database/sql prepared statements |
| **ID Enumeration** | UUID primary keys |
| **Brute Force** | Strict rate limit on login |
| **Type Safety** | PostgreSQL enums for critical fields |

---

## Future Enhancements

- API documentation (OpenAPI/Swagger)
- Two-factor authentication (2FA)
- Email notifications
- Transaction reconciliation
- Budget alerts
- Multi-currency support (advanced)
- Audit logging
- Soft deletes for compliance

---

## License

MIT

---

**Built with minimal, clean code for a secure finance dashboard backend.**

## Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd zorvyn-backend
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

4. **Set up the database**
   ```bash
   # Create database
   createdb zorvyn
   
   # Run migrations
   psql -U postgres -d zorvyn -f migration/schema.sql
   ```

5. **Build the application**
   ```bash
   go build -o zorvyn-backend
   ```

6. **Run the application**
   ```bash
   ./zorvyn-backend
   ```

## Docker Deployment

```bash
# Start services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop services
docker-compose down
```

## 📖 API Documentation

### Swagger UI 
- **Swagger Interface**: [http://localhost:3000/swagger/index.html](http://localhost:3000/swagger/index.html)
- **OpenAPI Spec**: [http://localhost:3000/swagger.json](http://localhost:3000/swagger.json)
- **Interactive Testing**: Swagger UI provides a full API testing interface with request/response examples

### API Reference

#### Authentication

##### Login
```http
POST /api/auth/login
Content-Type: application/json

{
  "username": "admin",
  "password": "password123"
}

Response:
{
  "success": true,
  "message": "login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expiresAt": "2026-04-05T03:52:00Z",
    "user": {
      "userId": "...",
      "username": "admin",
      "email": "admin@example.com",
      "role": "Admin",
      "status": "active"
    }
  }
}
```

### Users (Admin only)

All user endpoints require authentication. Include the JWT token in the Authorization header:
```
Authorization: Bearer <your-jwt-token>
```

#### Create User
```http
POST /api/users
Content-Type: application/json
Authorization: Bearer <token>

{
  "username": "john_doe",
  "email": "john@example.com",
  "passwordHash": "SecurePass123",
  "role": "Analyst",
  "status": "active"
}
```

#### List Users
```http
GET /api/users
Authorization: Bearer <token>
```

#### Get User
```http
GET /api/users/{userId}
Authorization: Bearer <token>
```

#### Update User
```http
PUT /api/users/{userId}
Authorization: Bearer <token>

{
  "username": "john_updated",
  "email": "john.updated@example.com"
}
```

#### Delete User
```http
DELETE /api/users/{userId}
Authorization: Bearer <token>
```

### Transactions

#### Create Transaction
```http
POST /api/transactions
Content-Type: application/json
Authorization: Bearer <token>

{
  "amount": 100.50,
  "currency": "USD",
  "type": "Income",
  "categoryId": "optional-category-uuid",
  "transactionDate": "2026-04-04T10:00:00Z",
  "description": "Salary payment"
}
```

#### Get Transaction
```http
GET /api/transactions/{transactionId}
Authorization: Bearer <token>
```

#### List User Transactions
```http
GET /api/users/{userId}/transactions
Authorization: Bearer <token>
```

#### Filter by Type
```http
GET /api/users/{userId}/transactions/type/{Income|Expense}
Authorization: Bearer <token>
```

#### Filter by Category
```http
GET /api/users/{userId}/transactions/category/{categoryId}
Authorization: Bearer <token>
```

#### Filter by Date Range
```http
GET /api/users/{userId}/transactions/range?startDate=2026-01-01&endDate=2026-04-04
Authorization: Bearer <token>
```

### Categories

#### Create Category
```http
POST /api/categories
Content-Type: application/json
Authorization: Bearer <token>

{
  "name": "Groceries"
}
```

#### List Categories
```http
GET /api/categories
Authorization: Bearer <token>
```

### Health Check (Public)
```http
GET /api/health
```

## 🔐 User Roles & Permissions

### Admin
- Full access to all operations
- Can create, update, and delete users
- Can manage all transactions and categories
- Can view all user data

### Analyst
- Can create and manage their own transactions
- Can view their own transaction history
- Can view categories
- Cannot create or modify users

### Viewer
- Read-only access to their own transactions
- Can view categories
- Cannot create, update, or delete any data

## Testing

Run all tests:
```bash
go test ./... -v
```

Run tests with coverage:
```bash
go test ./... -cover
```

Run specific package tests:
```bash
go test ./util/... -v
```

## Project Structure

```
zorvyn-backend/
├── controller/          # HTTP request handlers
│   ├── auth.go         # Auth context utilities
│   ├── auth_controller.go
│   ├── user_controller.go
│   ├── category_controller.go
│   ├── transaction_controller.go
│   └── response.go     # Response helpers
├── middleware/         # HTTP middleware
│   └── auth.go        # JWT authentication
├── migration/         # Database migrations
│   └── schema.sql
├── model/            # Data models
│   ├── user.go
│   ├── category.go
│   └── transaction.go
├── routes/           # Route definitions
│   └── routes.go
├── store/           # Database operations
│   ├── user_store.go
│   ├── category_store.go
│   └── transaction_store.go
├── util/            # Utility functions
│   ├── password.go
│   ├── validation.go
│   └── *_test.go    # Unit tests
├── main.go          # Application entry point
├── go.mod
├── go.sum
├── .env.example
├── .gitignore
├── docker-compose.yml
└── README.md
```

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DB_HOST` | PostgreSQL host | localhost |
| `DB_PORT` | PostgreSQL port | 5432 |
| `DB_USER` | Database user | postgres |
| `DB_PASSWORD` | Database password | postgres |
| `DB_NAME` | Database name | zorvyn |
| `DB_SSLMODE` | SSL mode | disable |
| `PORT` | Server port | :3000 |
| `JWT_SECRET` | JWT signing secret | dev-secret |

## Development

### Code Formatting
```bash
gofmt -w .
```

### Linting
```bash
go vet ./...
```

### Build for Production
```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o zorvyn-backend .
```

## Future Enhancements

- [ ] Add refresh token mechanism
- [ ] Add audit logging
- [ ] Add email verification
- [ ] Add password reset flow
- [ ] Add transaction filtering by amount range
- [ ] Add user profile avatars


## Contributor

Drumil Bhati

## Contact
drumibhati5@gmail.com