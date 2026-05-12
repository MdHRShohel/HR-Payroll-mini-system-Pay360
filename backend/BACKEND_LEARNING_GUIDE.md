# Pay360 Backend Learning Guide

This guide explains the backend in simple terms for someone who already knows JavaScript and wants to understand Go backend development.

## 1. What this backend does

Pay360 backend is a Go REST API for HR and payroll work.

It handles:

- employee CRUD
- attendance and leave tracking
- payroll generation
- payslip storage and retrieval
- JWT login and protected routes
- optional Redis caching

## 2. Big picture architecture

The backend is split into clear layers:

| Layer | Job |
| --- | --- |
| `main.go` | Starts the app and wires everything together |
| `config/` | Reads environment variables |
| `database/` | Connects to PostgreSQL and Redis, runs migrations |
| `handlers/` | HTTP endpoints and request/response handling |
| `services/` | Business logic |
| `repository/` | Database queries |
| `models/` | Data structures |
| `middleware/` | Auth and CORS |

Think of it like:

- **handler** = Express route/controller
- **service** = business logic layer
- **repository** = database access layer

## 3. Request flow

When a request hits the API:

1. Gin receives the HTTP request.
2. Middleware checks things like JWT or CORS.
3. Handler reads and validates input.
4. Handler calls a service if business logic is needed.
5. Service calls repositories.
6. Repository talks to PostgreSQL.
7. Response is sent back as JSON.

Example:

- `POST /api/v1/employees`
- handler parses JSON
- service/build helper normalizes data
- repository inserts row into `employees`
- response returns the saved employee

## 4. How `main.go` works

`main.go` is the starting point.

It does these steps:

1. Load `.env`
2. Read config
3. Connect to PostgreSQL
4. Run migrations
5. Connect to Redis if available
6. Create handlers, services, and repositories
7. Register routes
8. Start the server

This is the dependency wiring part of the app.

## 5. Important Go ideas to learn

### Variables and types

Go is strongly typed.

```go
var name string = "John"
salary := 50000.0
```

In JS, types are more flexible. In Go, you usually know the type early.

### Structs

Go uses structs instead of classes for most app data.

```go
type Employee struct {
    Name string
    Salary float64
}
```

### Methods

Methods belong to types.

```go
func (r *EmployeeRepository) List(ctx context.Context) ([]models.Employee, error)
```

### Multiple return values

Very common in Go:

```go
result, err := CalculatePayroll(input)
```

### Error handling

Go uses explicit error checks.

```go
if err != nil {
    return err
}
```

### Packages

Each folder is usually a package. Import paths connect the code.

## 6. The backend folders in this project

### `handlers/`

Handles HTTP requests and responses.

Examples:

- `handlers/employee.go`
- `handlers/auth.go`
- `handlers/payroll.go`

These files:

- read JSON
- validate input
- call services or repositories
- return JSON

### `services/`

Contains business rules.

Examples:

- `payroll_calculation.go`
- `payroll_service.go`
- `payslip_service.go`

This is where salary math and payroll orchestration live.

### `repository/`

Contains SQL queries and DB access.

Examples:

- `employee_repository.go`
- `payroll_repository.go`
- `payslip.go`

This layer should not know about HTTP.

### `models/`

Defines app data structures like:

- `Employee`
- `Attendance`
- `Leaves`
- `Payroll`
- `PayrollItem`
- `User`

### `database/`

Manages connections and migrations.

Files:

- `db.go`
- `redis.go`
- `migrate.go`
- `migrations/*.sql`

### `middleware/`

Cross-cutting logic:

- JWT auth
- CORS

## 7. Database schema you should understand

Main tables:

- `employees`
- `attendance`
- `leaves`
- `payroll`
- `payroll_items`
- `payslips`
- `users`

Key relationships:

- one employee can have many payroll records
- one payroll can have many payroll items
- one payroll can have one payslip
- attendance/leaves are stored per employee per month

## 8. Payroll logic in plain English

Payroll calculation is in `services/payroll_calculation.go`.

It does:

- base salary
- bonus
- allowance
- unpaid leave deduction
- tax
- net salary

Formula:

```text
gross = base salary + bonus + allowance
daily rate = base salary / 30
unpaid leave deduction = unpaid leaves * daily rate
tax = gross * tax rate
net = gross - unpaid leave deduction - tax
```

This file is a good place to start if you want to understand the core business logic.

## 9. Auth flow

JWT auth lives in:

- `handlers/auth.go`
- `middleware/auth.go`

Flow:

1. user logs in with email and password
2. backend checks user in `users`
3. password is hashed with SHA256 in this codebase
4. backend creates a JWT token
5. client sends the token in protected requests
6. middleware verifies the token

Note: the code mentions bcrypt as a production idea, but the current implementation uses SHA256.

## 10. Caching

Redis is optional.

If Redis is available:

- employee list and details can be cached
- payroll results can be cached

If Redis is down, the app still runs.

## 11. Important routes

Public:

- `GET /health`
- `GET /ready`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/register`

Protected:

- `GET /api/v1/employees`
- `POST /api/v1/employees`
- `GET /api/v1/payroll/:id`
- `POST /api/v1/payroll/generate`
- `GET /api/v1/payslips`

## 12. What to learn first in order

If you want to understand this backend step by step, learn in this order:

1. Go syntax: variables, structs, functions, errors
2. HTTP in Go with Gin
3. JSON binding and validation
4. PostgreSQL with `database/sql`
5. Repository pattern
6. Service layer and business logic
7. JWT auth and middleware
8. Redis caching
9. Background work with goroutines
10. Testing Go code

## 13. Mental map for JS developers

| JavaScript backend | Go backend |
| --- | --- |
| Express route | Gin handler |
| Controller | Handler |
| Service | Service |
| DAO/Model layer | Repository |
| `req`, `res` | `*gin.Context` |
| `try/catch` | `if err != nil` |
| classes | structs + methods |
| async/await | goroutines + channels, or normal sync code |

## 14. Things that matter in this codebase

- SQL uses PostgreSQL placeholders like `$1`, `$2`
- dates are normalized to the first day of the month in payroll
- payroll generation runs in a goroutine from the handler
- migrations are embedded into the Go binary
- the app can run without Redis

## 15. Best way to study this backend

Open files in this order:

1. `main.go`
2. `config/config.go`
3. `database/db.go`
4. `database/migrate.go`
5. `models/models.go`
6. `handlers/employee.go`
7. `services/payroll_calculation.go`
8. `services/payroll_service.go`
9. `repository/*.go`
10. `middleware/auth.go`

If you understand those files, you will understand the whole backend.

