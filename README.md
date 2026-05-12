# Pay360

Pay360 is a full-stack HR and payroll system for managing employees, attendance, leave, payroll, and payslips.

## Project overview

This repo contains the complete application:

- `backend/` - Go REST API
- `frontend/` - Next.js dashboard
- `docker-compose.yml` - full local stack
- `README.md` - project guide
- `.env.example` - sample environment variables

## Tech stack

| Layer | Technology |
| --- | --- |
| Frontend | Next.js, React, TypeScript, Tailwind CSS |
| Backend | Go, Gin |
| Database | PostgreSQL |
| Cache | Redis |
| Auth | JWT |
| Containers | Docker, Docker Compose |

## Architecture

The app follows a layered backend structure:

| Layer | Role |
| --- | --- |
| `main.go` | Wires config, database, routes, services, and middleware |
| `handlers/` | HTTP request and response layer |
| `services/` | Business logic and payroll calculations |
| `repository/` | PostgreSQL queries and data access |
| `models/` | Shared data structures |
| `database/` | DB and Redis setup, migrations |
| `middleware/` | JWT auth and CORS |

Request flow:

1. Browser or frontend sends request.
2. Gin route matches the endpoint.
3. Middleware checks auth and request rules.
4. Handler validates input and prepares the response.
5. Service applies business rules.
6. Repository reads or writes PostgreSQL.
7. JSON response returns to the client.

## Design system

The frontend uses a small reusable UI system instead of one-off page markup.

Main pieces:

- `frontend/components/ui/` - base UI primitives
- `AppShell` - app frame and navigation layout
- `Layout` - page wrapper
- `SectionCard`, `StatCard`, `PageHeader` - reusable dashboard blocks
- `FormField`, `StateMessage` - consistent form and state patterns

This keeps pages consistent and makes the UI easier to maintain.

## Business rules and calculations

Payroll generation is handled in Go and is based on:

- base salary
- bonus
- allowance
- unpaid leave deduction
- tax
- attendance shortfall deduction
- optional festival bonus percentage

Core calculation idea:

```text
gross salary = base salary + bonus + allowance
daily rate = base salary / 30
unpaid leave deduction = unpaid leaves * daily rate
tax = gross salary * tax rate
net salary = gross salary - deductions
```

The payroll service also:

- skips inactive employees
- stores payroll rows per employee per month
- stores payroll items for bonuses, deductions, and tax
- keeps payroll status as `draft`, `approved`, or `paid`

## Database structure

Main tables:

- `employees`
- `attendance`
- `leaves`
- `payroll`
- `payroll_items`
- `payslips`
- `users`

Important relationships:

- one employee can have many payroll records
- one payroll can have many payroll items
- one payroll can have one payslip
- attendance and leave are tracked by employee and month

## Features

- employee create, list, view, update, delete
- attendance tracking
- paid and unpaid leave tracking
- monthly payroll generation
- payroll status updates
- payslip storage and download
- JWT login and protected routes
- optional Redis caching
- CSV export for monthly payroll

## How to run from a fresh clone

### 1. Clone the repo

```bash
git clone https://github.com/MdHRShohel/HR-Payroll-mini-system-Pay360.git
cd HR-Payroll-mini-system-Pay360
```

### 2. Create environment file

```bash
cp .env.example .env
```

If you run locally without Docker, update `.env` values to match your machine.

### 3. Start the full stack with Docker

```bash
docker-compose up -d --build
```

This starts:

- PostgreSQL on `5432`
- Redis on `6379`
- backend on `8080`
- frontend on `3000`

### 4. Open the app

- Frontend: http://localhost:3000
- Backend health: http://localhost:8080/health
- Backend readiness: http://localhost:8080/ready
- Backend API: http://localhost:8080/api/v1

### 5. Stop the stack

```bash
docker-compose down
```

## Run locally without Docker

### Backend

```bash
cd backend
go mod download
go run main.go
```

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend uses `NEXT_PUBLIC_API_URL` for the backend base URL.

## Useful routes

### Public

- `GET /health`
- `GET /ready`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/register`

### Protected

- `GET /api/v1/employees`
- `POST /api/v1/employees`
- `GET /api/v1/employees/:id`
- `PUT /api/v1/employees/:id`
- `DELETE /api/v1/employees/:id`
- `POST /api/v1/payroll/generate`
- `GET /api/v1/payroll/:id`
- `GET /api/v1/payroll/month/:month`
- `GET /api/v1/payroll/employee/:employee_id`
- `GET /api/v1/payroll/export/:month`
- `GET /api/v1/payslips`

## Submission note

Submit the entire repository as-is. The repo already includes the backend, frontend, Docker setup, migrations, tests, and environment example needed to understand and run the project.

## Environment variables

Copy `.env.example` to `.env` and adjust values only if you are running outside Docker.

