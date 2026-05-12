# Pay360

Pay360 is a simple HR and payroll system. It helps you manage employees, attendance, leave, payroll, and payslips in one place.

## What is inside?

- Frontend: Next.js app for the dashboard and pages
- Backend: Go API for data and business logic
- Database: PostgreSQL for storing records
- Cache: Redis for faster responses where needed
- Containers: Docker and Docker Compose for easy setup

## What you can do

- Add, edit, and remove employees
- Track attendance by month
- Record paid and unpaid leave
- Generate payroll
- Create and download payslips
- Log in with JWT authentication

## Easiest way to run it

If you want the fastest setup, use Docker Compose.

```bash
docker-compose up -d
```

After that, open these links:

- Frontend: http://localhost:3000
- Backend health check: http://localhost:8080/health
- Backend API: http://localhost:8080/api/v1

If you want to stop everything:

```bash
docker-compose down
```

## Run it locally without Docker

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

The frontend runs on port 3000.

## Project layout

```text
pay360/
├── backend/     Go API, database code, handlers, services
├── frontend/    Next.js UI
├── docker-compose.yml
└── README.md
```

## Useful API routes

- `GET /health` - check if the backend is running
- `POST /api/v1/auth/login` - log in
- `GET /api/v1/employees` - list employees
- `POST /api/v1/payroll/generate` - generate payroll
- `GET /api/v1/payslips` - view payslips

## Need to know first

This project expects a database and environment variables to be available. If you use Docker Compose, those are already wired up for you.

If you run things manually, make sure the backend can reach PostgreSQL and Redis.
