# Pay360

Pay360 is an HR and payroll system for managing employees, attendance, leave, payroll, and payslips in one place.

## Stack

- Frontend: Next.js app for the dashboard and pages
- Backend: Go API for data and business logic
- Database: PostgreSQL for storing records
- Cache: Redis for faster responses where needed
- Containers: Docker and Docker Compose for easy setup

## Features

- Add, edit, and remove employees
- Track attendance by month
- Record paid and unpaid leave
- Generate payroll
- Create and download payslips
- Log in with JWT authentication

## What to submit

Submit the full project source, including:

- `backend/`
- `frontend/`
- `docker-compose.yml`
- `.env.example`
- migrations and seed data
- tests for payroll calculation

Do not submit real secrets or local environment files.

## Run with Docker

```bash
docker-compose up -d
```

After that, open these links:

- Frontend: http://localhost:3000
- Backend health check: http://localhost:8080/health
- Backend API: http://localhost:8080/api/v1

To stop everything:

```bash
docker-compose down
```

## Run locally without Docker

You can also run the frontend and backend separately.

### 1. Start the backend

```bash
cd backend
go mod download
go run main.go
```

The backend runs on port 8080 by default.

### 2. Start the frontend

```bash
cd frontend
npm install
npm run dev
```

The frontend runs on port 3000 and reads the API URL from `NEXT_PUBLIC_API_URL`.

## Project layout

```text
pay360/
├── backend/     Go API, database code, handlers, services
├── frontend/    Next.js UI
├── docker-compose.yml
└── README.md
```

## Useful routes

- `GET /health` - check if the backend is running
- `GET /ready` - check database readiness
- `POST /api/v1/auth/login` - log in
- `POST /api/v1/auth/register` - create an admin user
- `GET /api/v1/employees` - list employees
- `POST /api/v1/employees` - create an employee
- `GET /api/v1/payroll/:id` - view a payroll record
- `POST /api/v1/payroll/generate` - generate payroll
- `GET /api/v1/payslips` - view payslips

## Environment variables

Copy `.env.example` to `.env` for local development.

